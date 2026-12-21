package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// anchorFlagUsage is the help of --anchor on the commands that write a message about a line of a diff (#444).
const anchorFlagUsage = "the place in a diff this is about: diff:<id>#<path>:R9 (a line of the new file; L is the old one), :R9-R12 (a range) or @-14,9+14,17 (a hunk)"

// anchorHelp is the part of the Long help of reply and post about --anchor.
const anchorHelp = `Answering at a line of a diff: --anchor diff:<id>#src/jobs/retry.ts:R9 points the message at it (R is the new file, L the old one;
R9-R12 is a range, @-14,9+14,17 a hunk by its header's numbers). Copy the anchor from the message you answer: hub read shows it with its
quote, and the same anchor answers it. The hub checks it against the stored diff and quotes the line itself.`

// addAnchorFlag adds --anchor to a command that writes a message.
func addAnchorFlag(cmd *cobra.Command, anchor *string) {
	cmd.Flags().StringVar(anchor, "anchor", "", anchorFlagUsage)
}

// anchorRequest parses --anchor into the request's field: nil for none. A text that isn't an anchor is a usage error (exit 2) with the
// hub's own hint; whether the diff holds it is the hub's to say.
func anchorRequest(text string) (*client.DiffAnchor, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	a, err := diffanchor.Parse(text)
	if err != nil {
		var ke *kernel.Error
		if errors.As(err, &ke) {
			return nil, &exitError{code: ExitUsage, msg: "--anchor: " + ke.Message, hint: ke.Hint}
		}
		return nil, err
	}
	out := &client.DiffAnchor{Kind: client.DiffAnchorKindDiff, DiffId: a.DiffID, Path: a.Path}
	if a.Hunk != "" {
		out.Hunk = &a.Hunk
		return out, nil
	}
	side, line, end := client.DiffAnchorSide(a.Side), a.Line, a.EndLine
	out.Side, out.Line, out.EndLine = &side, &line, &end
	return out, nil
}

// anchorOfMessage is the anchor a message carries, in the domain's form; ok is false for a message with none (or one in a kind this CLI
// doesn't know).
func anchorOfMessage(m client.Message) (diffanchor.Anchor, bool) {
	if m.Anchor == nil || m.Anchor.Kind != client.DiffAnchorKindDiff {
		return diffanchor.Anchor{}, false
	}
	a := diffanchor.Anchor{Kind: diffanchor.KindDiff, DiffID: m.Anchor.DiffId, Path: m.Anchor.Path}
	if m.Anchor.Hunk != nil {
		a.Hunk = *m.Anchor.Hunk
	}
	if m.Anchor.Side != nil {
		a.Side = string(*m.Anchor.Side)
	}
	if m.Anchor.Line != nil {
		a.Line, a.EndLine = *m.Anchor.Line, *m.Anchor.Line
	}
	if m.Anchor.EndLine != nil {
		a.EndLine = *m.Anchor.EndLine
	}
	return a, true
}

// writeAnchor prints what an anchored message is about above its text: the anchor in its text form (the one `hub reply --anchor` takes
// back), then the rows it points at with their line numbers. Rows around the anchor are not shown (the hub keeps them for wakes).
func writeAnchor(w io.Writer, m client.Message) {
	a, ok := anchorOfMessage(m)
	if !ok || m.DeletedAt != nil {
		return
	}
	var q *diffanchor.Quote
	if m.Quote != nil {
		q = quoteOfMessage(*m.Quote)
	}
	writeAnchorBlock(w, a, q)
}

// writeEventAnchor is writeAnchor for a message.posted event from the stream, whose payload holds both as stored.
func writeEventAnchor(w io.Writer, payload map[string]any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	var ev struct {
		Anchor *diffanchor.Anchor `json:"anchor"`
		Quote  *diffanchor.Quote  `json:"quote"`
	}
	if json.Unmarshal(raw, &ev) != nil || ev.Anchor == nil || ev.Anchor.Kind != diffanchor.KindDiff {
		return
	}
	writeAnchorBlock(w, *ev.Anchor, ev.Quote)
}

func writeAnchorBlock(w io.Writer, a diffanchor.Anchor, q *diffanchor.Quote) {
	_, _ = fmt.Fprintln(w, "  ↳ on "+a.String())
	if q == nil {
		return
	}
	for _, l := range q.Lines {
		if l.Context {
			continue
		}
		_, _ = fmt.Fprintln(w, "    "+quoteRow(l))
	}
	if q.Truncated {
		_, _ = fmt.Fprintf(w, "    … more rows: the anchor covers more than %d\n", diffanchor.MaxQuoteLines)
	}
}

// quoteRow is a row of a diff for a terminal: the sign, the line number it has (the new file's, else the old one's) and its text.
func quoteRow(l diffanchor.QuoteLine) string {
	n := l.N
	if l.T == "-" || n == 0 {
		n = l.O
	}
	text := l.S
	if l.Withheld {
		text = "(withheld: the secret check would refuse this row)"
	}
	return fmt.Sprintf("%s %4d │ %s", l.T, n, text)
}

func quoteOfMessage(q client.DiffQuote) *diffanchor.Quote {
	out := &diffanchor.Quote{Path: q.Path}
	if q.OldPath != nil {
		out.OldPath = *q.OldPath
	}
	out.Truncated = q.Truncated != nil && *q.Truncated
	for _, l := range q.Lines {
		row := diffanchor.QuoteLine{T: string(l.T), Withheld: l.Withheld != nil && *l.Withheld, Context: l.Context != nil && *l.Context}
		if l.O != nil {
			row.O = *l.O
		}
		if l.N != nil {
			row.N = *l.N
		}
		if l.S != nil {
			row.S = *l.S
		}
		out.Lines = append(out.Lines, row)
	}
	return out
}
