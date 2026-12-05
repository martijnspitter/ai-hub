package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// `hub search` (#288): one line per thread, nothing else: agents pay per token. Then `hub read <thread> --around <msg>`
// reads only what surrounds the match. The server decides what may be found: the same as reading.
func newSearchCmd(opts *options, stdout io.Writer) *cobra.Command {
	var limit int
	var after string
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Find threads: words, \"phrases\", in:#dev from:@anna after:2026-12-01 before:… has:card; then hub read <thread> --around <msg>",
		Long: `Find the threads you may read that match. One line per thread:

  <thread> <where> · <title> · <age> · "…snippet with **matches**…" [→ <message>]

The arrow names the matching message when it isn't the thread's first. Read just around it:

  hub read <thread> --around <message> [--context 3]

Query: words (all must match), "exact phrases", -excluded, a or b, and
  in:#dev   from:@anna   from:@anna/agent   after:2026-12-01   before:2026-12-31   is:open   has:card
A code or an id (ENG-1234, #238, parser.go) matches as written. Case and accents are ignored.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 || limit > 50 {
				return &exitError{code: ExitUsage, msg: "--limit takes 1 to 50", hint: "refine the query, or page with --after"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.SearchParams{Q: strings.Join(args, " "), Limit: &limit}
			if after != "" {
				params.After = &after
			}
			resp, err := s.api.SearchWithResponse(cmd.Context(), params)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, compactSearch{Data: resp.JSON200.Data, NextCursor: resp.JSON200.NextCursor})
			}
			return renderSearch(stdout, params.Q, resp.JSON200.Data, resp.JSON200.NextCursor)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 10, "how many threads (1 to 50)")
	cmd.Flags().StringVar(&after, "after", "", "cursor from a previous page")
	return cmd
}

// compactSearch is --json: the hits as the API gives them, and no next_cursor when there is no next page.
type compactSearch struct {
	Data       []client.SearchHit `json:"data"`
	NextCursor *string            `json:"next_cursor,omitempty"`
}

func renderSearch(w io.Writer, q string, hits []client.SearchHit, next *string) error {
	if len(hits) == 0 {
		_, err := fmt.Fprintln(w, "No matches.")
		return err
	}
	for _, h := range hits {
		line := fmt.Sprintf("%s %s · %s · %s · %q", h.ThreadId, where(h.Space), oneLine(h.Title), hitAge(h.LastActivityAt), markdownMarks(h.Snippet))
		if h.MessageId != h.ThreadId {
			line += " → " + h.MessageId
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	if next != nil {
		_, err := fmt.Fprintf(w, "More: hub search %q --after %s\n", q, *next)
		return err
	}
	return nil
}

// where is #dev for a channel, dm for a direct conversation, swarm for a swarm channel.
func where(s struct {
	Id   string  `json:"id"`
	Kind string  `json:"kind"`
	Name *string `json:"name,omitempty"`
},
) string {
	switch {
	case s.Name != nil:
		return "#" + *s.Name
	case s.Kind == "direct":
		return "dm"
	default:
		return s.Kind
	}
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// markdownMarks shows the server's <mark> markers as **bold**, as an agent reads emphasis best.
func markdownMarks(snippet string) string {
	return strings.NewReplacer("<mark>", "**", "</mark>", "**").Replace(snippet)
}

// hitAge is how long ago, in one or two characters and a unit: now, 5m, 3h, 2d, 6w, 5mo, 2y.
func hitAge(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 14*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d < 60*24*time.Hour:
		return fmt.Sprintf("%dw", int(d.Hours()/24/7))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dmo", int(d.Hours()/24/30))
	default:
		return fmt.Sprintf("%dy", int(d.Hours()/24/365))
	}
}
