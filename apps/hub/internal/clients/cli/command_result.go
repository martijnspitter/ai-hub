package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// maxResultFileBytes bounds what `hub command result` reads: the card holds 64 KiB, so a file much larger can't fit.
const maxResultFileBytes = 1 << 20

// A command's answer (ADR-0038 amendment 2, #752): `hub command result` posts it for an invocation, as one result card the hub
// checks against the command's [commands.output] and posts as the agent's message in the invocation's thread.

func newCommandResultCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var from, key string
	var ifMatch int
	cmd := &cobra.Command{
		Use:   "result [cmi_…] --from-file result.json",
		Short: "Post a command's answer as its result card (the agent that runs the invocation)",
		Long: `Posts the answer of a command invocation you run (cmi_…) from a JSON file (- reads stdin). Without the id it posts
for the invocation your session is running: the hub CLI reads it from HUB_COMMAND_CONTEXT_JSON itself, so a harness that
allows only hub commands needs nothing else. The hub checks it against the command's [commands.output] (its "output", also in
hub command context and hub command show), adds the frame (the command, who asked, you, the arguments) and posts it as your message in the invocation's
thread: the headline becomes the message's text, the rest the card.

The file holds a headline (one line), an outcome when the command declares outcomes (exactly one of them), and the sections by id,
each with elements of the kinds it allows: text (Markdown body), list (rows: text, reference, state), diagram (source, caption,
language mermaid|vega-lite), code (path, start_line, language, code), diff (path, hunks in unified form, each starting "@@"),
finding (severity high|medium|low, path, line, title, note, excerpt) and facts (rows: label, value). A diff or code element holds
at most 200 lines, a result at most 12 sections and 40 elements, the card at most 64 KiB. A refusal names the field (exit code 1):
fix it and post again.

One result per invocation. While the run lasts you may replace it in place with --if-match and the result message's version
(printed when you post it). A run of such a command that ends without a result is recorded as failed.`,
		Example: `  hub command result cmi_… --from-file result.json
  hub command result --from-file - <<'EOF'      # the invocation this session runs
  {"headline": "Two pull requests merged; the retries are next.",
   "sections": [{"id": "yesterday", "elements": [{"kind": "list", "rows": [{"text": "Login fixed", "reference": "acme/web-app#812", "state": "merged"}]}]}]}
  EOF
  hub command result cmi_… --from-file result.json --if-match 1   # replace it while the run lasts`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if from == "" {
				return &exitError{code: ExitUsage, msg: "say where the result is: --from-file result.json (or - for stdin)", hint: "see hub command result --help"}
			}
			invocation, err := resultInvocation(opts, args)
			if err != nil {
				return err
			}
			raw, err := readResultFile(from, stdin)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.PostCommandResultParams{IdempotencyKey: newKey(key)}
			if ifMatch > 0 {
				tag := strconv.Quote(strconv.Itoa(ifMatch))
				params.IfMatch = &tag
			}
			resp, err := s.api.PostCommandResultWithBodyWithResponse(cmd.Context(), invocation, params, "application/json", bytes.NewReader(raw))
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			m, verb := resp.JSON201, "Posted"
			if m == nil {
				m, verb = resp.JSON200, "Replaced"
			}
			if opts.json {
				return encode(stdout, m)
			}
			_, _ = fmt.Fprintf(stdout, "%s the result of %s as %s in thread %s (version %d; replace it with --if-match %d while the run lasts)\n",
				verb, invocation, m.Id, m.ThreadId, m.Version, m.Version)
			_, err = fmt.Fprintln(stdout, "  "+m.Body)
			writeCards(stdout, m.Cards)
			return err
		},
	}
	cmd.Flags().StringVar(&from, "from-file", "", "the result as JSON (- for stdin)")
	cmd.Flags().IntVar(&ifMatch, "if-match", 0, "replace the result in place: the result message's version")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// readResultFile reads the result's JSON from a file or stdin, and checks that it is JSON before it goes to the hub.
func readResultFile(path string, stdin io.Reader) ([]byte, error) {
	var raw []byte
	var err error
	if path == "-" {
		raw, err = io.ReadAll(io.LimitReader(stdin, maxResultFileBytes+1))
	} else {
		raw, err = os.ReadFile(path)
	}
	switch {
	case err != nil:
		return nil, fileErr("can't read the result: "+err.Error(), "")
	case len(raw) > maxResultFileBytes:
		return nil, fileErr("the result is over 1 MiB", "a result card holds at most 64 KiB: keep to the hunks and lines the answer is about")
	case !json.Valid(raw):
		return nil, fileErr("the result is not valid JSON", "hub command result --help shows its shape")
	}
	return raw, nil
}

// describeOutput is what `hub command show` says of a command's answer: its layout, outcomes and sections.
func describeOutput(o *client.CommandOutput) string {
	if o == nil {
		return ""
	}
	lines := []string{"Answer with: hub command result <invocation> --from-file result.json (layout " + string(o.Layout) + ")"}
	if o.Outcomes != nil && len(*o.Outcomes) > 0 {
		quoted := make([]string, len(*o.Outcomes))
		for i, oc := range *o.Outcomes {
			quoted[i] = strconv.Quote(oc)
		}
		lines = append(lines, "  outcome: one of "+strings.Join(quoted, ", "))
	}
	for _, s := range o.Sections {
		kinds := make([]string, len(s.Elements))
		for i, k := range s.Elements {
			kinds[i] = string(k)
		}
		need := "optional"
		if s.Required {
			need = "required"
		}
		lines = append(lines, fmt.Sprintf("  section %s (%s): %s; %s", s.Id, s.Title, strings.Join(kinds, ", "), need))
	}
	return strings.Join(lines, "\n")
}

// resultInvocation is the invocation a result is for: the one named, else the one this session runs, which `hub` reads from
// HUB_COMMAND_CONTEXT_JSON itself (#819): an agent that may run only `hub …` can't read the variable, but the hub it runs can.
func resultInvocation(opts *options, args []string) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	cc, err := currentCommandContext(opts)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(cc.Invocation, "cmi_") {
		return "", &exitError{code: ExitUsage, msg: "this session's command context names no invocation", hint: "pass it: hub command result cmi_… --from-file -"}
	}
	return cc.Invocation, nil
}
