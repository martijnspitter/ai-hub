package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The Overview of a thread (#548, glossary: Overview): where it stands, kept current by its agents. `hub overview <thread>`
// prints it (the same as `hub read <thread> --overview`), `hub overview set <thread> …` changes its own fields: only
// agents may (a person's token gets exit code 5, 403 `agent_only`).

func newOverviewCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "overview <thread>",
		Short: "A thread's Overview: where it stands (agents keep it current with hub overview set)",
		Long: `Print where a thread stands, the same as hub read <thread> --overview: the Overview its agents keep current (status,
goal, decisions, open points, steps), what the hub derives (who is at work, what waits on whom, pull requests and issues
with their state, participants, recent activity), and the Progress counted from them.

  hub overview msg_…                              # print it
  hub overview set msg_… --status blocked --goal "…"   # an agent keeps it current (see hub overview set --help)

The status shown is derived: done once the thread is closed or an agent says so, blocked when an agent says so, waiting
while an ask or handoff waits on a person, running while an agent's turn runs, else idle.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			return readOverview(cmd, s, opts, stdout, readFlags{ref: args[0], limit: limit})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "how many activity entries at most")
	cmd.AddCommand(newOverviewSetCmd(opts, stdin, stdout))
	return cmd
}

var decisionRef = regexp.MustCompile(`^(.+?)\s*@(msg_[0-9a-z]{26})$`)

func newOverviewSetCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		status, goal, key                      string
		decisions, open, progress, done, stuck []string
		version                                int
	)
	cmd := &cobra.Command{
		Use:   "set <thread> [-]",
		Short: "Keep a thread's Overview current: its status, goal, decisions and open points (agents only)",
		Long: `Change the fields of a thread's Overview that you pass; the others stay. Do it when the status, a decision or an
open point changes: it is where someone who just arrived reads where the thread stands. Only agents may (a person asks
their agent to). Nothing goes in a message for it.

A list you pass replaces the whole list (hub overview <thread> shows what is there now); an empty one clears it. Flags:

  --status running|waiting|blocked|done|idle   what you say; the hub adds the facts (an open ask: waiting, your turn
                                                running: running, a closed thread: done). Say blocked or done yourself;
                                                saying running or idle clears a blocked.
  --goal "…"                                    what the work is for, on one line
  --decision "…"                                a decision, oldest first; "… @msg_…" links the message it was made in
  --open-point "…"                              a point still open; --in-progress-point, --done-point, --stuck-point set
                                                its state. Repeat a flag for more. The points are listed by state: open, in progress, done, stuck.

For steps, owners of open points or an empty list, pass JSON on stdin (the body of update_thread_overview) with -:

  echo '{"steps":[{"title":"Schema","state":"done"},{"title":"Data","state":"working"}],"decisions":[]}' | hub overview set msg_… -

Without --version the update applies to the Overview as it is now; with it, only to that version (exit code 4 if it
changed since). Don't put secrets in: the hub refuses them.`,
		Example: `  hub overview set msg_… --status blocked --goal "Move staging to the new region" --stuck-point "Waiting on the DB credentials"
  hub overview set msg_… --decision "Schema first, data after @msg_01jd7k6n9fexbr5q2w8y3zt4hr" --done-point "Schema"`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := overviewBody(cmd, args, stdin, flagValues{status: status, goal: goal, decisions: decisions, open: open, progress: progress, done: done, stuck: stuck})
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			v := version
			if !cmd.Flags().Changed("version") {
				cur, err := s.api.GetThreadOverviewWithResponse(cmd.Context(), args[0], &client.GetThreadOverviewParams{ActivityLimit: intp(0)})
				if err = checkBody(s.server, cur, err); err != nil {
					return err
				}
				v = cur.JSON200.Overview.Version
			}
			resp, err := s.api.UpdateThreadOverviewWithResponse(cmd.Context(), args[0],
				&client.UpdateThreadOverviewParams{IfMatch: strconv.Quote(strconv.Itoa(v)), IdempotencyKey: newKey(key)}, body)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Updated the Overview of %s (version %d): %s\n", args[0], resp.JSON200.Version, resp.JSON200.Status)
			return err
		},
	}
	f := cmd.Flags()
	f.StringVar(&status, "status", "", "running, waiting, blocked, done or idle")
	f.StringVar(&goal, "goal", "", "what the work is for, on one line")
	f.StringArrayVar(&decisions, "decision", nil, "a decision (repeat; \"… @msg_…\" links its message); replaces the list")
	f.StringArrayVar(&open, "open-point", nil, "a point still open (repeat); replaces the list of open points")
	f.StringArrayVar(&progress, "in-progress-point", nil, "an open point somebody is on (repeat)")
	f.StringArrayVar(&done, "done-point", nil, "an open point that is done (repeat)")
	f.StringArrayVar(&stuck, "stuck-point", nil, "an open point that is stuck (repeat)")
	f.IntVar(&version, "version", 0, "update only this version of the Overview (hub overview --json shows it)")
	f.StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// openPoints builds the list of open points from the four state flags (grouped by state, in the order of the flags
// above); nil when none was passed.
func openPoints(cmd *cobra.Command, open, progress, done, stuck []string) *[]client.OverviewOpenPointInput {
	byFlag := map[string]struct {
		state  client.OverviewOpenPointState
		values []string
	}{
		"open-point":        {client.OverviewOpenPointStateOpen, open},
		"in-progress-point": {client.OverviewOpenPointStateInProgress, progress},
		"done-point":        {client.OverviewOpenPointStateDone, done},
		"stuck-point":       {client.OverviewOpenPointStateStuck, stuck},
	}
	var out []client.OverviewOpenPointInput
	passed := false
	for _, name := range []string{"open-point", "in-progress-point", "done-point", "stuck-point"} {
		if cmd.Flags().Changed(name) {
			passed = true
			for _, v := range byFlag[name].values {
				out = append(out, client.OverviewOpenPointInput{Text: strings.TrimSpace(v), State: byFlag[name].state})
			}
		}
	}
	if !passed {
		return nil
	}
	if out == nil {
		out = []client.OverviewOpenPointInput{}
	}
	return &out
}

// flagValues are the values of the flags of `hub overview set`; cmd.Flags().Changed says which were passed.
type flagValues struct {
	status, goal                           string
	decisions, open, progress, done, stuck []string
}

// overviewBody is the update the arguments, stdin (with -) and the flags ask for: the JSON first, the flags on top.
func overviewBody(cmd *cobra.Command, args []string, stdin io.Reader, v flagValues) (client.UpdateThreadOverviewRequest, error) {
	var body client.UpdateThreadOverviewRequest
	if len(args) == 2 {
		if args[1] != "-" {
			return body, &exitError{code: ExitUsage, msg: "unexpected argument " + args[1], hint: "pass - to read the JSON body from stdin"}
		}
		raw, err := io.ReadAll(io.LimitReader(stdin, 1<<20))
		if err != nil {
			return body, err
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return body, &exitError{code: ExitUsage, msg: "stdin is not an Overview update: " + err.Error(), hint: "send JSON like {\"status\":\"blocked\",\"goal\":\"…\"}"}
		}
	}
	f := cmd.Flags()
	if f.Changed("status") {
		st := client.OverviewStatus(v.status)
		body.Status = &st
	}
	if f.Changed("goal") {
		body.Goal = &v.goal
	}
	if f.Changed("decision") {
		body.Decisions = decisionList(v.decisions)
	}
	if pts := openPoints(cmd, v.open, v.progress, v.done, v.stuck); pts != nil {
		body.OpenPoints = pts
	}
	if body.Status == nil && body.Goal == nil && body.Decisions == nil && body.OpenPoints == nil && body.Steps == nil {
		return body, &exitError{code: ExitUsage, msg: "nothing to set", hint: "pass --status, --goal, --decision, --open-point or JSON on stdin (hub overview set --help)"}
	}
	return body, nil
}

func decisionList(texts []string) *[]client.OverviewDecision {
	l := make([]client.OverviewDecision, len(texts))
	for i, d := range texts {
		l[i] = client.OverviewDecision{Text: d}
		if m := decisionRef.FindStringSubmatch(d); m != nil {
			id := m[2]
			l[i] = client.OverviewDecision{Text: m[1], MessageId: &id}
		}
	}
	return &l
}
