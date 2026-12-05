package tui

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/desktopnotify"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Talking to the hub. Every call runs in a tea.Cmd so the update loop never blocks on the network.

const (
	pageSize     = 200 // the API's maximum page size
	threadsPage  = 50  // latest-activity-first threads loaded per conversation or channel, and per "load older"
	expandRecent = 10  // the most recently active threads with replies show their replies inline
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
	channelsLoadedMsg      struct{ channels []client.Channel }
	conversationsLoadedMsg struct{ conversations []client.DirectConversation }
	usersLoadedMsg         struct{ users []client.User }
	spaceLoadedMsg         struct {
		spaceID string
		wanted  int // how many of the latest threads were asked for
		threads []client.Thread
		older   bool                    // the hub has threads older than these
		loaded  map[string]loadedThread // the threads whose messages were (re)fetched
	}
	conversationStartedMsg struct{ conversation client.DirectConversation }
	sentMsg                struct{ message client.Message }
	inboxLoadedMsg         struct{ items []client.InboxItem }
	presenceLoadedMsg      struct {
		presence map[string]client.RunnerPresence
	}
	notifyFailedMsg struct{ err error }
	itemDoneMsg     struct {
		item     client.InboxItem
		explicit bool // the user pressed d; done because it was seen says nothing
	}
	askAnsweredMsg struct{ ask client.Ask }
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
	return listAll(func(after *string, limit *int) ([]client.Channel, *string, error) {
		resp, err := api.ListChannelsWithResponse(ctx, &client.ListChannelsParams{After: after, Limit: limit})
		if err != nil {
			return nil, nil, unreachable(err)
		}
		if resp.JSON200 == nil {
			return nil, nil, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
		}
		return resp.JSON200.Data, resp.JSON200.NextCursor, nil
	})
}

// loadPresence loads the presence of these agents (get_agent_presence, #139).
func loadPresence(ctx context.Context, api client.ClientWithResponsesInterface, agentIDs []string) tea.Cmd {
	if len(agentIDs) == 0 {
		return nil
	}
	return func() tea.Msg {
		out := make(map[string]client.RunnerPresence, len(agentIDs))
		for _, id := range agentIDs {
			resp, err := api.GetAgentPresenceWithResponse(ctx, id)
			if err != nil {
				return failedMsg{unreachable(err)}
			}
			if resp.JSON200 == nil {
				return failedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
			}
			out[id] = resp.JSON200.Presence
		}
		return presenceLoadedMsg{out}
	}
}

// loadConversations loads the caller's direct conversations, latest activity first.
func loadConversations(ctx context.Context, api client.ClientWithResponsesInterface) tea.Cmd {
	return func() tea.Msg {
		all, err := listAll(func(after *string, limit *int) ([]client.DirectConversation, *string, error) {
			resp, err := api.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{After: after, Limit: limit})
			if err != nil {
				return nil, nil, unreachable(err)
			}
			if resp.JSON200 == nil {
				return nil, nil, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return resp.JSON200.Data, resp.JSON200.NextCursor, nil
		})
		if err != nil {
			return failedMsg{err}
		}
		return conversationsLoadedMsg{all}
	}
}

// loadUsers loads everyone in the org, for @ autocomplete.
func loadUsers(ctx context.Context, api client.ClientWithResponsesInterface) tea.Cmd {
	return func() tea.Msg {
		all, err := listAll(func(after *string, limit *int) ([]client.User, *string, error) {
			resp, err := api.ListUsersWithResponse(ctx, &client.ListUsersParams{After: after, Limit: limit})
			if err != nil {
				return nil, nil, unreachable(err)
			}
			if resp.JSON200 == nil {
				return nil, nil, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return resp.JSON200.Data, resp.JSON200.NextCursor, nil
		})
		if err != nil {
			return failedMsg{err}
		}
		return usersLoadedMsg{all}
	}
}

// listAll follows the cursor of a list operation to the end.
func listAll[T any](page func(after *string, limit *int) ([]T, *string, error)) ([]T, error) {
	var all []T
	var after *string
	limit := pageSize
	for {
		data, next, err := page(after, &limit)
		if err != nil {
			return nil, err
		}
		all = append(all, data...)
		if after = next; after == nil {
			return all, nil
		}
	}
}

// loadedThread is a thread with all its messages, oldest (the root) first.
type loadedThread struct {
	thread   client.Thread
	messages []client.Message
}

// loadSpace loads the latest wanted threads of a channel or direct conversation, and the messages of the most
// recently active threads with replies plus those in extra. Threads whose activity is unchanged since have was
// loaded are not fetched again. A thread in extra that isn't among the latest is added to the threads.
func loadSpace(ctx context.Context, api client.ClientWithResponsesInterface, spaceID string, direct bool, wanted int, have map[string]time.Time, extra []string) tea.Cmd {
	return func() tea.Msg {
		threads, older, err := listThreads(ctx, api, spaceID, direct, wanted)
		if err != nil {
			return failedMsg{err}
		}
		want := []string{}
		listed := map[string]bool{}
		for _, t := range threads {
			listed[t.Id] = true
			at, ok := have[t.Id]
			fresh := ok && at.Equal(t.LastActivityAt)
			if !fresh && (slices.Contains(extra, t.Id) || t.ReplyCount > 0 && len(want) < expandRecent) {
				want = append(want, t.Id)
			}
		}
		for _, id := range extra {
			if !listed[id] {
				want = append(want, id)
			}
		}
		out := spaceLoadedMsg{spaceID: spaceID, wanted: wanted, threads: threads, older: older, loaded: map[string]loadedThread{}}
		for _, id := range want {
			lt, err := fetchThread(ctx, api, id)
			if err != nil {
				return failedMsg{err}
			}
			out.loaded[id] = lt
			if !listed[id] {
				out.threads = append(out.threads, lt.thread)
			}
		}
		return out
	}
}

// listThreads returns the latest wanted threads (latest activity first), following the cursor, and whether the hub
// has older ones.
func listThreads(ctx context.Context, api client.ClientWithResponsesInterface, spaceID string, direct bool, wanted int) ([]client.Thread, bool, error) {
	var all []client.Thread
	var after *string
	for {
		limit := min(wanted-len(all), pageSize)
		data, next, err := listThreadsPage(ctx, api, spaceID, direct, after, limit)
		if err != nil {
			return nil, false, err
		}
		all = append(all, data...)
		if after = next; after == nil || len(all) >= wanted {
			return all, after != nil, nil
		}
	}
}

func listThreadsPage(ctx context.Context, api client.ClientWithResponsesInterface, spaceID string, direct bool, after *string, limit int) ([]client.Thread, *string, error) {
	if direct {
		resp, err := api.ListDirectConversationThreadsWithResponse(ctx, spaceID, &client.ListDirectConversationThreadsParams{After: after, Limit: &limit})
		if err != nil {
			return nil, nil, unreachable(err)
		}
		if resp.JSON200 == nil {
			return nil, nil, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
		}
		return resp.JSON200.Data, resp.JSON200.NextCursor, nil
	}
	resp, err := api.ListThreadsWithResponse(ctx, spaceID, &client.ListThreadsParams{After: after, Limit: &limit})
	if err != nil {
		return nil, nil, unreachable(err)
	}
	if resp.JSON200 == nil {
		return nil, nil, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
	}
	return resp.JSON200.Data, resp.JSON200.NextCursor, nil
}

// fetchThread loads a whole thread, oldest message first.
func fetchThread(ctx context.Context, api client.ClientWithResponsesInterface, threadID string) (loadedThread, error) {
	var out loadedThread
	var after *string
	limit := pageSize
	for {
		resp, err := api.GetThreadWithResponse(ctx, threadID, &client.GetThreadParams{After: after, Limit: &limit})
		if err != nil {
			return out, unreachable(err)
		}
		if resp.JSON200 == nil {
			return out, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
		}
		out.thread = resp.JSON200.Thread
		out.messages = append(out.messages, resp.JSON200.Messages...)
		if after = resp.JSON200.NextCursor; after == nil {
			return out, nil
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
		return sentMsg{message: *resp.JSON201}
	}
}

// postDirect starts a thread in a direct conversation.
func postDirect(ctx context.Context, api client.ClientWithResponsesInterface, conversationID, key, body string) tea.Cmd {
	return func() tea.Msg {
		msg, err := postDirectMessage(ctx, api, conversationID, key, body)
		if err != nil {
			return sendFailedMsg{err}
		}
		return sentMsg{message: msg}
	}
}

func postDirectMessage(ctx context.Context, api client.ClientWithResponsesInterface, conversationID, key, body string) (client.Message, error) {
	resp, err := api.PostDirectMessageWithResponse(ctx, conversationID, &client.PostDirectMessageParams{IdempotencyKey: key}, client.PostMessageRequest{Body: body})
	if err != nil {
		return client.Message{}, unreachable(err)
	}
	if resp.JSON201 == nil {
		return client.Message{}, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
	}
	return *resp.JSON201, nil
}

// startConversation starts (or continues) the direct conversation with exactly these handles.
func startConversation(ctx context.Context, api client.ClientWithResponsesInterface, handles []string) tea.Cmd {
	return func() tea.Msg {
		c, err := createConversation(ctx, api, handles)
		if err != nil {
			return sendFailedMsg{err}
		}
		return conversationStartedMsg{c}
	}
}

// postToNewConversation starts the conversation with handles, then posts the first message in it.
func postToNewConversation(ctx context.Context, api client.ClientWithResponsesInterface, handles []string, key, body string) tea.Cmd {
	return func() tea.Msg {
		c, err := createConversation(ctx, api, handles)
		if err != nil {
			return sendFailedMsg{err}
		}
		msg, err := postDirectMessage(ctx, api, c.Id, key, body)
		if err != nil {
			return sendFailedMsg{err}
		}
		return sentMsg{message: msg}
	}
}

func createConversation(ctx context.Context, api client.ClientWithResponsesInterface, handles []string) (client.DirectConversation, error) {
	resp, err := api.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: newIdempotencyKey()},
		client.CreateDirectConversationRequest{Participants: handles})
	if err != nil {
		return client.DirectConversation{}, unreachable(err)
	}
	switch {
	case resp.JSON201 != nil:
		return *resp.JSON201, nil
	case resp.JSON200 != nil:
		return *resp.JSON200, nil
	default:
		return client.DirectConversation{}, apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())
	}
}

// postReply replies in a thread.
func postReply(ctx context.Context, api client.ClientWithResponsesInterface, threadID, key, body string) tea.Cmd {
	return func() tea.Msg {
		resp, err := api.ReplyToThreadWithResponse(ctx, threadID, &client.ReplyToThreadParams{IdempotencyKey: key}, client.ReplyToThreadRequest{Body: body})
		if err != nil {
			return sendFailedMsg{unreachable(err)}
		}
		if resp.JSON201 == nil {
			return sendFailedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
		}
		return sentMsg{message: *resp.JSON201}
	}
}

// notify raises a desktop notification; only a failure comes back as a message.
func notify(ctx context.Context, n desktopnotify.Notifier, note desktopnotify.Notification) tea.Cmd {
	return func() tea.Msg {
		if err := n.Notify(ctx, note); err != nil {
			return notifyFailedMsg{err: err}
		}
		return nil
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

// completeItem marks an inbox item done; explicit when the user asked for it.
func completeItem(ctx context.Context, api client.ClientWithResponsesInterface, id string, explicit bool) tea.Cmd {
	return func() tea.Msg {
		resp, err := api.CompleteInboxItemWithResponse(ctx, id, &client.CompleteInboxItemParams{IdempotencyKey: newIdempotencyKey()})
		if err != nil {
			return failedMsg{unreachable(err)}
		}
		if resp.JSON200 == nil {
			return failedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
		}
		return itemDoneMsg{item: *resp.JSON200, explicit: explicit}
	}
}

// answerAsk answers an ask for the caller (owner-only: the hub refuses agent tokens).
func answerAsk(ctx context.Context, api client.ClientWithResponsesInterface, id, answer string) tea.Cmd {
	return func() tea.Msg {
		resp, err := api.AnswerAskWithResponse(ctx, id, &client.AnswerAskParams{IdempotencyKey: newIdempotencyKey()},
			client.AnswerAskRequest{Answer: answer})
		if err != nil {
			return failedMsg{unreachable(err)}
		}
		if resp.JSON200 == nil {
			return failedMsg{apiProblem(resp.ApplicationproblemJSONDefault, resp.StatusCode())}
		}
		return askAnsweredMsg{ask: *resp.JSON200}
	}
}

// newIdempotencyKey returns a fresh Idempotency-Key for one write.
func newIdempotencyKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
