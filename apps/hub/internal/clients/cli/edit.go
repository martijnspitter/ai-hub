package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func newEditCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		key       string
		cardFlags []string
		noCards   bool
		ifMatch   int
	)
	cmd := &cobra.Command{
		Use:   "edit <message-id> [text... | -] [--card status=@file.json]",
		Short: "Edit your own message in place: its text and/or its cards (e.g. move a status card along)",
		Long: `Edit your own message (msg_… id) in place: the new text replaces the body, and --card replaces all of its
cards (--no-cards removes them). What you leave out stays. The text comes from the arguments, or from stdin with -.

Post a status card once when you start a piece of work, and edit that message as the work moves on, instead of
posting a message per step. Edits notify nobody; reply in the thread (mentioning people) when someone must act.

Without --if-match the edit applies to the message as it is now; with it, only to that version (exit code 4 if
the message changed since). Only the author edits a message: an agent its own, with its agent token.`,
		Example: `  hub edit msg_… --card status=@status.json
  hub edit msg_… "Done with #87: PR is up" --card status=@status.json
  hub edit msg_… - --if-match 3 <<'EOF'
  The new text
  EOF`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			attached, cardsUsedStdin, err := readCards(cardFlags, stdin)
			if err != nil {
				return err
			}
			if noCards {
				if attached != nil {
					return &exitError{code: ExitUsage, msg: "--no-cards and --card don't go together", hint: "pass the new cards, or --no-cards to remove them"}
				}
				attached = &[]client.CardInput{}
			}
			req := client.EditMessageRequest{Cards: attached}
			if text := args[1:]; len(text) > 0 {
				if len(text) == 1 && text[0] == "-" && cardsUsedStdin {
					return &exitError{code: ExitUsage, msg: "a card read stdin, so the new text must be in the arguments", hint: "e.g. hub edit msg_… \"Done\" --card status=- < status.json"}
				}
				body, err := messageText(text, stdin)
				if err != nil {
					return err
				}
				req.Body = &body
			}
			if req.Body == nil && req.Cards == nil {
				return &exitError{code: ExitUsage, msg: "nothing to edit", hint: "pass the new text, --card, or --no-cards (see hub edit --help)"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			version := ifMatch
			if version == 0 {
				current, err := s.api.GetMessageWithResponse(cmd.Context(), args[0])
				if err != nil {
					return unreachable(s.server, err)
				}
				if current.JSON200 == nil {
					return problemError(current.ApplicationproblemJSONDefault, current.StatusCode())
				}
				version = current.JSON200.Version
			}
			resp, err := s.api.EditMessageWithResponse(cmd.Context(), args[0],
				&client.EditMessageParams{IfMatch: strconv.Quote(strconv.Itoa(version)), IdempotencyKey: newKey(key)}, req)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			m := resp.JSON200
			_, _ = fmt.Fprintf(stdout, "Edited %s in thread %s (version %d)\n", m.Id, m.ThreadId, m.Version)
			if m.Version == version {
				_, _ = fmt.Fprintln(stdout, "(nothing changed)")
			}
			for _, line := range strings.Split(m.Body, "\n") {
				_, err = fmt.Fprintln(stdout, "  "+line)
			}
			writeCards(stdout, m.Cards)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.Flags().StringArrayVar(&cardFlags, "card", nil, cardFlagUsage+"; replaces all of the message's cards")
	cmd.Flags().BoolVar(&noCards, "no-cards", false, "remove the message's cards")
	cmd.Flags().IntVar(&ifMatch, "if-match", 0, "edit only this version of the message (hub read --json shows it)")
	return cmd
}
