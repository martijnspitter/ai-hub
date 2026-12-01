package tui

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/martijnspitter/ai-hub/internal/client"
)

// Talking to the hub. Every call runs in a tea.Cmd so the update loop never blocks on the network.

const (
	pageSize     = 200 // the API's maximum page size
	threadsShown = 50  // latest-activity-first threads loaded per channel
)

// problem is an API problem or a transport error, shown in the status line.
type problem struct {
	msg  string
	hint string
}

func (p *problem) Error() string { return p.msg }

// apiProblem turns a problem+json response into an error with the API's code and hint.
func apiProblem(p *client.Problem, status int) error {
	if p == nil {
		return &problem{msg: fmt.Sprintf(textUnexpected, status)}
	}
	msg := p.Title + " (" + p.Code + ")"
	if p.Detail != nil && *p.Detail != "" {
		msg += ": " + *p.Detail
	}
	if p.Errors != nil {
		for _, e := range *p.Errors {
			msg += "; " + e.Field + ": " + e.Detail
		}
	}
	hint := ""
	if p.Hint != nil {
		hint = *p.Hint
	}
	return &problem{msg: msg, hint: hint}
}

func unreachable(err error) error {
	return &problem{msg: fmt.Sprintf(textUnreachable, err)}
}

// Messages the commands send back to the model.
type (
	channelsLoadedMsg struct{ channels []client.Channel }
	threadsLoadedMsg  struct {
		channelID string
		threads   []client.Thread
	}
	threadLoadedMsg struct {
		thread   client.Thread
		messages []client.Message
	}
	sentMsg struct {
		message   client.Message
		newThread bool
	}
	inboxLoadedMsg struct{ items []client.InboxItem }
	itemDoneMsg    struct{ item client.InboxItem }
	sendFailedMsg  struct{ err error }
	failedMsg      struct{ err error }
	changeMsg      Change
)

func loadChannels(ctx context.Context, api client.ClientWithResponsesInterface) tea.Cmd {
	return func() tea.Msg {
		channels, err := listChannels(ctx, api)
		if err != nil {
			return failedMsg{err}
		}
		return channelsLoadedMsg{channels}
	}
}

// listChannels returns every channel, following the cursor.
func listChannels(ctx context.Context, api client.ClientWithResponsesInterface) ([]client.Channel, error) {
	var all []client.Channel
	var after *string
	limit := pageSize
	for {
		resp, err := api.ListChannelsWithResponse(ctx, &client.ListChannelsParams{After: after, Limit: &limit})
		if err != nil {
			return nil, unreachable(err)
		}
		if resp.JSON200 == nil {
			return nil, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
		}
		all = append(all, resp.JSON200.Data...)
		if after = resp.JSON200.NextCursor; after == nil {
			return all, nil
		}
	}
}

// loadThreads loads a channel's threads, latest activity first (like `hub read <channel>`).
func loadThreads(ctx context.Context, api client.ClientWithResponsesInterface, channelID string) tea.Cmd {
	return func() tea.Msg {
		limit := threadsShown
		resp, err := api.ListThreadsWithResponse(ctx, channelID, &client.ListThreadsParams{Limit: &limit})
		if err != nil {
			return failedMsg{unreachable(err)}
		}
		if resp.JSON200 == nil {
			return failedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
		}
		return threadsLoadedMsg{channelID: channelID, threads: resp.JSON200.Data}
	}
}

// loadThread loads a whole thread, oldest message first.
func loadThread(ctx context.Context, api client.ClientWithResponsesInterface, threadID string) tea.Cmd {
	return func() tea.Msg {
		var out threadLoadedMsg
		var after *string
		limit := pageSize
		for {
			resp, err := api.GetThreadWithResponse(ctx, threadID, &client.GetThreadParams{After: after, Limit: &limit})
			if err != nil {
				return failedMsg{unreachable(err)}
			}
			if resp.JSON200 == nil {
				return failedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
			}
			out.thread = resp.JSON200.Thread
			out.messages = append(out.messages, resp.JSON200.Messages...)
			if after = resp.JSON200.NextCursor; after == nil {
				return out
			}
		}
	}
}

// postThread starts a thread in a channel.
func postThread(ctx context.Context, api client.ClientWithResponsesInterface, channelID, key, body string) tea.Cmd {
	return func() tea.Msg {
		resp, err := api.PostMessageWithResponse(ctx, channelID, &client.PostMessageParams{IdempotencyKey: key}, client.PostMessageRequest{Body: body})
		if err != nil {
			return sendFailedMsg{unreachable(err)}
		}
		if resp.JSON201 == nil {
			return sendFailedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
		}
		return sentMsg{message: *resp.JSON201, newThread: true}
	}
}

// postReply replies in a thread.
func postReply(ctx context.Context, api client.ClientWithResponsesInterface, threadID, key, body string) tea.Cmd {
	return func() tea.Msg {
		resp, err := api.ReplyToThreadWithResponse(ctx, threadID, &client.ReplyToThreadParams{IdempotencyKey: key}, client.PostMessageRequest{Body: body})
		if err != nil {
			return sendFailedMsg{unreachable(err)}
		}
		if resp.JSON201 == nil {
			return sendFailedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
		}
		return sentMsg{message: *resp.JSON201}
	}
}

// loadInbox loads the caller's open inbox items, newest first (like `hub inbox`).
func loadInbox(ctx context.Context, api client.ClientWithResponsesInterface) tea.Cmd {
	return func() tea.Msg {
		limit := pageSize
		resp, err := api.ListInboxWithResponse(ctx, &client.ListInboxParams{Limit: &limit})
		if err != nil {
			return failedMsg{unreachable(err)}
		}
		if resp.JSON200 == nil {
			return failedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
		}
		return inboxLoadedMsg{items: resp.JSON200.Data}
	}
}

// completeItem marks an inbox item done.
func completeItem(ctx context.Context, api client.ClientWithResponsesInterface, id string) tea.Cmd {
	return func() tea.Msg {
		resp, err := api.CompleteInboxItemWithResponse(ctx, id, &client.CompleteInboxItemParams{IdempotencyKey: newIdempotencyKey()})
		if err != nil {
			return failedMsg{unreachable(err)}
		}
		if resp.JSON200 == nil {
			return failedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
		}
		return itemDoneMsg{item: *resp.JSON200}
	}
}

// newIdempotencyKey returns a fresh Idempotency-Key for one write.
func newIdempotencyKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
