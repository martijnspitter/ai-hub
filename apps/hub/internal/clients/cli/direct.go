package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// dmArgs splits `hub dm` arguments into handles and text: the first argument is always a handle, and so is
// every following one that starts with @ and has no spaces; the rest is the message.
func dmArgs(args []string) (handles, text []string) {
	handles = []string{args[0]}
	rest := args[1:]
	for len(rest) > 0 && strings.HasPrefix(rest[0], "@") && !strings.ContainsAny(rest[0], " \t\n") {
		handles = append(handles, rest[0])
		rest = rest[1:]
	}
	return handles, rest
}

// agentDMHelp says where a direct message lands when an agent is on either side (ADR-0008, #833).
const agentDMHelp = `Where it lands: an agent counts as its owner. As Anna's agent, "hub dm bob" goes to the conversation of Anna and Bob (the
one Anna has with him), shown "on behalf of Anna", and Anna gets it like any message there. Anna's agent is not a participant
of it, so it is woken only when mentioned or when someone replies in a thread it wrote in. "hub dm anna/agent" from Bob goes to
the same conversation and wakes her agent. Anna with her own agent ("hub dm anna/agent" as Anna) is a conversation of its own.`

func newDMCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		key       string
		cardFlags []string
		repo      string
		sched     scheduleFlags
	)
	cmd := &cobra.Command{
		Use:   "dm <handle> [@handle...] [text... | -] [--card facts=@file.json] [--repo github.com/acme/web-app] [--at time | --in delay]",
		Short: "Message people or agents directly (continues the conversation with exactly them, if any)",
		Long:  "Message people or agents directly (continues the conversation with exactly them, if any).\n\n" + agentDMHelp + "\n\n" + markdownTextHelp + "\n\n" + sendLaterHelp,
		Example: `  hub dm bob "Can you review the migration?"
  hub dm @bob @carol/agent - <<'EOF'
  Multi-line message…
  EOF
  hub dm bob "Morning! Can you look at the PR?" --at "tomorrow 09:00"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			later, err := sched.resolve(cmd, time.Now())
			if err != nil {
				return err
			}
			handles, rest := dmArgs(args)
			attached, cardsUsedStdin, err := readCards(cardFlags, stdin)
			if err != nil {
				return err
			}
			text, err := postText(rest, stdin, cardsUsedStdin)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			// One invocation makes two writes; derive both keys from one so --idempotency-key retries both.
			base := newKey(key)
			conv, err := s.api.CreateDirectConversationWithResponse(cmd.Context(),
				&client.CreateDirectConversationParams{IdempotencyKey: base + ":conversation"},
				client.CreateDirectConversationRequest{Participants: handles})
			if err != nil {
				return unreachable(s.server, err)
			}
			c := conv.JSON201
			if c == nil {
				c = conv.JSON200
			}
			if c == nil {
				return problemOfResponse(conv)
			}
			req := postRequest(text, attached, repo, later)
			req.Addressed = &handles // so a message to someone's agent, which lands in its owner's conversation, still wakes it (#833)
			resp, err := s.api.PostDirectMessageWithResponse(cmd.Context(), c.Id,
				&client.PostDirectMessageParams{IdempotencyKey: base + ":message", HubTrigger: trigger(opts.sys)}, req)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if resp.JSON202 != nil {
				return printScheduled(stdout, opts, "Scheduled", *resp.JSON202, "to "+actors(c.Participants), later.noteOf())
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			_, err = fmt.Fprintf(stdout, "Sent to %s as %s · conversation %s · thread %s\n  reply with: hub reply %s \"…\"\n",
				actors(c.Participants), resp.JSON201.Author.DisplayName, c.Id, resp.JSON201.ThreadId, resp.JSON201.ThreadId)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.Flags().StringArrayVar(&cardFlags, "card", nil, cardFlagUsage)
	cmd.Flags().StringVar(&repo, "repo", "", repoFlagUsage("this"))
	sched.add(cmd)
	return cmd
}

func newConversationsCmd(opts *options, stdout io.Writer) *cobra.Command {
	var limit int
	var after string
	cmd := &cobra.Command{
		Use:   "conversations",
		Short: "List your direct conversations (latest activity first)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.ListDirectConversationsParams{Limit: &limit}
			if after != "" {
				params.After = &after
			}
			resp, err := s.api.ListDirectConversationsWithResponse(cmd.Context(), params)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderConversations(stdout, resp.JSON200.Data, resp.JSON200.NextCursor)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "how many conversations")
	cmd.Flags().StringVar(&after, "after", "", "cursor from a previous page")
	return cmd
}

// readDirect prints a direct conversation's threads.
func readDirect(cmd *cobra.Command, s *session, opts *options, stdout io.Writer, ref string, after *string, limit int, archived bool) error {
	conv, err := s.api.GetDirectConversationWithResponse(cmd.Context(), ref)
	if err = checkBody(s.server, conv, err); err != nil {
		return err
	}
	resp, err := s.api.ListDirectConversationThreadsWithResponse(cmd.Context(), ref, &client.ListDirectConversationThreadsParams{After: after, Limit: &limit, Archived: archivedParam(archived)})
	if err = checkBody(s.server, resp, err); err != nil {
		return err
	}
	if opts.json {
		return encode(stdout, resp.JSON200)
	}
	return renderDirectThreads(stdout, *conv.JSON200, resp.JSON200.Data, resp.JSON200.NextCursor, archived)
}
