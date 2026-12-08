package cli

import (
	"fmt"
	"io"
	"strings"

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

func newDMCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		key       string
		cardFlags []string
		repo      string
	)
	cmd := &cobra.Command{
		Use:   "dm <handle> [@handle...] [text... | -] [--card facts=@file.json] [--repo github.com/acme/web-app]",
		Short: "Message people or agents directly (continues the conversation with exactly them, if any)",
		Long:  "Message people or agents directly (continues the conversation with exactly them, if any).\n\n" + markdownTextHelp,
		Example: `  hub dm bob "Can you review the migration?"
  hub dm @bob @carol/agent - <<'EOF'
  Multi-line message…
  EOF`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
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
				return problemError(conv.ApplicationproblemJSONDefault, conv.StatusCode())
			}
			resp, err := s.api.PostDirectMessageWithResponse(cmd.Context(), c.Id,
				&client.PostDirectMessageParams{IdempotencyKey: base + ":message", HubTrigger: trigger(opts.sys)}, postRequest(text, attached, repo))
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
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
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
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
	if err != nil {
		return unreachable(s.server, err)
	}
	if conv.JSON200 == nil {
		return problemError(conv.ApplicationproblemJSONDefault, conv.StatusCode())
	}
	resp, err := s.api.ListDirectConversationThreadsWithResponse(cmd.Context(), ref, &client.ListDirectConversationThreadsParams{After: after, Limit: &limit, Archived: archivedParam(archived)})
	if err != nil {
		return unreachable(s.server, err)
	}
	if resp.JSON200 == nil {
		return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
	}
	if opts.json {
		return encode(stdout, resp.JSON200)
	}
	return renderDirectThreads(stdout, *conv.JSON200, resp.JSON200.Data, resp.JSON200.NextCursor, archived)
}
