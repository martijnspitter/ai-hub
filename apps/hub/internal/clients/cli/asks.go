package cli

import (
	"fmt"
	"io"
	"math"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Asks (#12): questions that wait for a person's answer, and agents' wake approvals (ADR-0008). Anyone can ask;
// only the people asked answer, as themselves, at a terminal (ADR-0027).

func newAsksCmd(opts *options, stdout io.Writer) *cobra.Command {
	var (
		all   bool
		limit int
		after string
	)
	cmd := &cobra.Command{
		Use:   "asks",
		Short: "List asks for you (and the ones you asked) that wait for an answer",
		Long: `List the asks for you, such as wake approvals for your agent, and the asks you asked, newest first.
Without --all only open asks are shown. Answer one with: hub ask answer <ask-id> <answer>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.ListAsksParams{Limit: &limit}
			if after != "" {
				params.After = &after
			}
			if all {
				params.State = &[]client.AskState{client.AskStateOpen, client.AskStateAnswered, client.AskStateExpired, client.AskStateCancelled}
			}
			resp, err := s.api.ListAsksWithResponse(cmd.Context(), params)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderAsks(stdout, resp.JSON200.Data, resp.JSON200.NextCursor)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "include answered, expired and cancelled asks")
	cmd.Flags().IntVar(&limit, "limit", 50, "how many asks")
	cmd.Flags().StringVar(&after, "after", "", "cursor from a previous page")
	return cmd
}

func newAskCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ask",
		Short: "Ask people a question, answer an ask, or show one",
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(newAskCreateCmd(opts, stdin, stdout), newAskTemplateCmd(stdout), newAskAnswerCmd(opts, stdin, stdout, stderr), newAskShowCmd(opts, stdout))
	return cmd
}

func newAskCreateCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		to           []string
		thread       string
		kind         string
		options      []string
		expires      time.Duration
		consequence  string
		irreversible bool
		key          string
		from         string
	)
	cmd := &cobra.Command{
		Use:   "create --to <handle>[,<handle>] [--thread <msg_…>] [--kind text|choice|approve] [--option …] [--consequence …] [--irreversible] [question… | -]",
		Short: "Ask people a question that waits for their answer",
		Long: `Ask people a question that waits for their answer. It is posted as your message: a reply in --thread, or a new
thread in your direct conversation with the people asked (as an agent, your owner's with them: asking Bob as Anna's
agent is the conversation of Anna and Bob, and his answer still reaches you). They get it in their inbox and answer with
hub ask answer; their answer comes back to you as their reply in the thread (wait for it with hub wait --thread).

  hub ask create --to anna --kind approve "May I merge #12 now that CI is green?"
  hub ask create --to anna,bob --kind choice --option Postgres --option SQLite --thread msg_… "Which database?"
  hub ask create --to anna --kind approve --consequence "Deploys v2 to production." --irreversible "May I deploy?"

Approve asks, and choice asks with up to 4 options, show as an approval card with buttons: --consequence says on
it what happens when it is approved (as your words), --irreversible makes the card ask to confirm an answer that
can't be undone. Asks are for people: agents never answer them.

An agent asking a person must hand over the context to decide it, or the hub refuses (422 ask_context_incomplete,
with a hint naming what is missing): a context, an analysis of every option, a recommendation, and a diagram and a
code example (or, when no code is involved at all, why not). That is a whole file: write it from the template and send it

  hub ask template > ask.md
  hub ask create --from-file ask.md        # or --from-file - for stdin

With --from-file the question, kind, options and context come from the file; --to, --thread and --expires given as
flags replace the file's. People asking may use the flags alone.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var req client.CreateAskRequest
			if from != "" {
				var err error
				if req, err = askRequestFromFile(cmd, from, stdin, args); err != nil {
					return err
				}
				if cmd.Flags().Changed("to") {
					req.For = to
				}
				if cmd.Flags().Changed("thread") {
					req.ThreadId = &thread
				}
				if cmd.Flags().Changed("expires") {
					req.ExpiresIn = intp(int(math.Ceil(expires.Seconds())))
				}
			} else {
				var err error
				if req, err = askRequestFromFlags(to, kind, options, thread, consequence, irreversible, expires, args, stdin); err != nil {
					return err
				}
			}
			if len(req.For) == 0 {
				return &exitError{code: ExitUsage, msg: "--to is required", hint: "name the people to ask, e.g. --to anna"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.CreateAskWithResponse(cmd.Context(), &client.CreateAskParams{IdempotencyKey: newKey(key)}, req)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			a := resp.JSON201
			if opts.json {
				return encode(stdout, a)
			}
			_, err = fmt.Fprintf(stdout, "Asked %s: %s (thread %s)\n(wait for the answer with: hub wait --thread %s · or: hub ask show %s --wait 10m)\n",
				actors(a.AskedFor), a.Id, a.ThreadId, a.ThreadId, a.Id)
			return err
		},
	}
	cmd.Flags().StringSliceVar(&to, "to", nil, "handles of the people to ask (comma-separated or repeated)")
	cmd.Flags().StringVar(&thread, "thread", "", "ask in this thread (any msg_… id in it)")
	cmd.Flags().StringVar(&kind, "kind", "text", "text, choice or approve")
	cmd.Flags().StringArrayVar(&options, "option", nil, "an option to choose from (--kind choice; repeat for each)")
	cmd.Flags().DurationVar(&expires, "expires", 0, "expire unanswered after this long, e.g. 4h (default: never)")
	cmd.Flags().StringVar(&consequence, "consequence", "", "approve and choice asks: what happens when it is approved, in one line (shown on the approval card)")
	cmd.Flags().BoolVar(&irreversible, "irreversible", false, "approve and choice asks: the answer can't be undone, so the approval card asks to confirm it")
	cmd.Flags().StringVar(&from, "from-file", "", "read the whole ask from a Markdown file (- for stdin): front matter and ## Context, ## Option: <label>, ## Recommendation; see hub ask template")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// askRequestFromFlags is the ask the flags and the question text describe.
func askRequestFromFlags(to []string, kind string, options []string, thread, consequence string, irreversible bool, expires time.Duration, args []string, stdin io.Reader) (client.CreateAskRequest, error) {
	if len(to) == 0 {
		return client.CreateAskRequest{}, &exitError{code: ExitUsage, msg: "--to is required", hint: "name the people to ask, e.g. --to anna"}
	}
	question, err := messageText(args, stdin)
	if err != nil {
		return client.CreateAskRequest{}, err
	}
	req := client.CreateAskRequest{Kind: client.CreateAskRequestKind(kind), Question: question, For: to}
	if thread != "" {
		req.ThreadId = &thread
	}
	if len(options) > 0 {
		req.Options = &options
	}
	if expires > 0 {
		req.ExpiresIn = intp(int(math.Ceil(expires.Seconds())))
	}
	if consequence != "" {
		req.Consequence = &consequence
	}
	if irreversible {
		req.Irreversible = &irreversible
	}
	return req, nil
}

// askRequestFromFile is the ask a file describes. The file carries the question, kind, options, consequence and
// context, so those flags and the question text are refused next to it instead of silently ignored.
func askRequestFromFile(cmd *cobra.Command, path string, stdin io.Reader, args []string) (client.CreateAskRequest, error) {
	for _, name := range []string{"kind", "option", "consequence", "irreversible"} {
		if cmd.Flags().Changed(name) {
			return client.CreateAskRequest{}, fileErr("--"+name+" and --from-file don't go together: the file says it", "put it in the file's front matter or sections")
		}
	}
	if len(args) > 0 {
		return client.CreateAskRequest{}, fileErr("a question and --from-file don't go together: the file's front matter has the question", "put it in the file as question:")
	}
	f, err := readAskFile(path, stdin)
	if err != nil {
		return client.CreateAskRequest{}, err
	}
	return f.request(), nil
}

func newAskAnswerCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var key, note string
	cmd := &cobra.Command{
		Use:   "answer <ask-id> <answer…> [--note <text>]",
		Short: "Answer an ask that is for you: approve, deny, approve-talk, approve-thread, a choice or text (owner-only)",
		Long: `Answer an ask that is for you. Approve and wake asks take approve or deny (wake-ups for work also
approve-talk: wake up, but read-only; wake-ups for talk also approve-thread: wake up, and let the same sender's
follow-ups in that thread wake your agent without asking, for 24 hours or until you revoke it with
hub agent grants revoke); a handoff's card (hub handoff) takes work, talk or decline; other choice asks one of their
options; text asks any text.

  hub ask answer ask_… approve
  hub ask answer ask_… "after lunch"
  hub ask answer ask_… postgres --note "Rename the flag to cache_backend."

A choice or approve answer (not a text ask, a wake ask or a handoff's card) can carry a note: Markdown that goes with
the answer, up to 4,000 characters. The asking agent gets the choice and the note together, so say there what else
it should do. --note - types the note at the terminal after you confirm: finish it with Ctrl-D.

Answering is owner-only: you confirm it on your terminal, which agents can't (ADR-0027).`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			id, answer := args[0], strings.Join(args[1:], " ")
			readNote := note == "-"
			if readNote {
				note = ""
			}
			got, err := s.api.GetAskWithResponse(cmd.Context(), id, &client.GetAskParams{})
			if err = checkBody(s.server, got, err); err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub ask answer",
				answerQuestion(answer, note, readNote, got.JSON200.AskedBy.DisplayName, s.server, got.JSON200.Question)); err != nil {
				return err
			}
			if readNote { // after the confirmation, which reads its line from the same terminal
				raw, err := io.ReadAll(io.LimitReader(stdin, 1<<20))
				if err != nil {
					return err
				}
				note = string(raw)
			}
			req := client.AnswerAskRequest{Answer: answer}
			if strings.TrimSpace(note) != "" {
				req.Note = &note
			}
			resp, err := s.api.AnswerAskWithResponse(cmd.Context(), id, &client.AnswerAskParams{IdempotencyKey: newKey(key)},
				req)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Answered %s: %s\n", resp.JSON200.Id, deref(resp.JSON200.Answer))
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.Flags().StringVar(&note, "note", "", "choice and approve asks: a note that goes with the answer (Markdown, up to 4,000 characters); - types it at the terminal")
	return cmd
}

// answerQuestion is what the owner confirms: the answer, its note (typed after the confirmation for --note -), and the ask.
func answerQuestion(answer, note string, noteFromTerminal bool, asker, server, question string) string {
	text := fmt.Sprintf("Answer %q to %s's ask on %s?\n  %s", answer, asker, server, preview(question, 200))
	switch {
	case noteFromTerminal:
		text += "\n  with a note you type next (finish with Ctrl-D)"
	case strings.TrimSpace(note) != "":
		text += "\n  with the note: " + preview(note, 200)
	}
	return text
}

func newAskShowCmd(opts *options, stdout io.Writer) *cobra.Command {
	var wait time.Duration
	cmd := &cobra.Command{
		Use:     "show <ask-id> [--wait 10m]",
		Aliases: []string{"get"},
		Short:   "Show an ask with its whole context; with --wait, wait for its answer while it is open",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			deadline := time.Now().Add(wait)
			for {
				params := &client.GetAskParams{}
				if left := time.Until(deadline); left > 0 {
					params.Wait = intp(int(math.Ceil(min(left, waitPoll).Seconds())))
				}
				resp, err := s.api.GetAskWithResponse(cmd.Context(), args[0], params)
				if err = checkBody(s.server, resp, err); err != nil {
					return err
				}
				a := resp.JSON200
				if a.State == client.AskStateOpen && time.Until(deadline) > 0 {
					continue
				}
				if opts.json {
					return encode(stdout, a)
				}
				if err := renderAsk(stdout, *a, true); err != nil {
					return err
				}
				if a.State == client.AskStateOpen && wait > 0 {
					return &exitError{code: ExitTimeout, msg: fmt.Sprintf("no answer within %s", wait), hint: "check again later: hub ask show " + a.Id}
				}
				return nil
			}
		},
	}
	cmd.Flags().DurationVar(&wait, "wait", 0, "wait this long for an answer while the ask is open (exit code 11 without one)")
	return cmd
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// askStatus is "open", "answered approve by Anna (@anna) at 10:40", "expired" or "cancelled (question deleted)".
func askStatus(a client.Ask) string {
	switch {
	case a.State == client.AskStateAnswered && a.AnsweredBy != nil:
		return fmt.Sprintf("answered %q by %s (@%s) at %s", deref(a.Answer), a.AnsweredBy.DisplayName, a.AnsweredBy.Handle, when(a.AnsweredAt))
	case a.State == client.AskStateOpen && a.ExpiresAt != nil:
		return "open until " + a.ExpiresAt.Local().Format("2006-01-02 15:04")
	case a.State == client.AskStateCancelled:
		return "cancelled (question deleted)"
	}
	return string(a.State)
}

// renderAsk prints an ask; full adds its context, the analysis of each option and the recommendation (#609), which
// a list leaves out.
func renderAsk(w io.Writer, a client.Ask, full bool) error {
	_, _ = fmt.Fprintf(w, "%s · %s · %s\n  asked by %s (@%s) for %s, in thread %s\n", a.Id, a.Kind, askStatus(a),
		a.AskedBy.DisplayName, a.AskedBy.Handle, actors(a.AskedFor), a.ThreadId)
	if a.Question != "" {
		for _, line := range strings.Split(a.Question, "\n") {
			_, _ = fmt.Fprintln(w, "  > "+line)
		}
	}
	if len(a.Options) > 0 {
		_, _ = fmt.Fprintf(w, "  options: %s\n", strings.Join(answerWords(a.Options), " | "))
	}
	if n := strings.TrimSpace(deref(a.AnswerNote)); n != "" {
		_, _ = fmt.Fprintf(w, "  note: %s\n", strings.ReplaceAll(n, "\n", "\n        "))
	}
	if c := deref(a.Consequence); c != "" {
		_, _ = fmt.Fprintf(w, "  what happens: %s\n", c)
	}
	if a.Irreversible != nil && *a.Irreversible {
		_, _ = fmt.Fprintln(w, "  can't be undone")
	}
	renderAskContext(w, a, full)
	return nil
}

// renderAskContext prints what the asker handed over to decide (#609): all of it for show, a pointer in a list.
func renderAskContext(w io.Writer, a client.Ask, full bool) {
	analyses := []client.AskOptionAnalysis{}
	if a.Analyses != nil {
		analyses = *a.Analyses
	}
	context, recommendation, noCode := strings.TrimSpace(deref(a.Context)), strings.TrimSpace(deref(a.Recommendation)), strings.TrimSpace(deref(a.NoCodeReason))
	if context == "" && len(analyses) == 0 && recommendation == "" && noCode == "" {
		return
	}
	if !full {
		if recommendation != "" {
			_, _ = fmt.Fprintf(w, "  recommends: %s\n", preview(recommendation, 200))
		}
		_, _ = fmt.Fprintf(w, "  with context: hub ask show %s\n", a.Id)
		return
	}
	section := func(title, text string) {
		if text != "" {
			_, _ = fmt.Fprintf(w, "\n## %s\n\n%s\n", title, text)
		}
	}
	section("Context", context)
	for _, an := range analyses {
		section("Option: "+an.Option, strings.TrimSpace(an.Analysis))
	}
	section("Recommendation", recommendation)
	section("No code", noCode)
}

// answerWords spells options the way `hub ask answer` takes them: approve_talk as approve-talk, approve_thread as
// approve-thread.
func answerWords(options []string) []string {
	out := make([]string, len(options))
	for i, o := range options {
		if o == "approve_talk" || o == "approve_thread" {
			o = strings.ReplaceAll(o, "_", "-")
		}
		out[i] = o
	}
	return out
}

func renderAsks(w io.Writer, asks []client.Ask, next *string) error {
	if len(asks) == 0 {
		_, err := fmt.Fprintln(w, "No open asks.")
		return err
	}
	for i, a := range asks {
		if i > 0 {
			_, _ = fmt.Fprintln(w)
		}
		if err := renderAsk(w, a, false); err != nil {
			return err
		}
	}
	return footer(w, next, "hub asks --after %s", "hub ask answer <ask-id> <answer> to answer · hub read <thread-id> for the context")
}

func newAgentPolicyCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "Show who may wake your agent and whether you are asked first (owner-only)",
		Long: `Show your agent's wake policy (ADR-0008): who may wake it, and whether waking it for talk (read-only) or
work (may change code) is automatic, asks you first, or is denied. Messages you or your agent write never need
your approval. Change it with hub agent policy set.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetAgentPolicyWithResponse(cmd.Context(), &client.GetAgentPolicyParams{})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderPolicy(stdout, *resp.JSON200)
		},
	}
	var wakeTalk, wakeWork, senders, awayCover, key string
	set := &cobra.Command{
		Use:   "set [--wake-talk auto|ask_owner|deny] [--wake-work …] [--senders anyone|<handle>,…] [--away-cover on|off]",
		Short: "Change who may wake your agent and whether you are asked first (owner-only)",
		Long: `Change your agent's wake policy; what you don't pass stays as it is.

  hub agent policy set --wake-talk auto            # answer questions without asking me
  hub agent policy set --wake-work deny            # never start work on my machine
  hub agent policy set --senders bob,carol         # only Bob and Carol (and me) may wake it
  hub agent policy set --senders anyone

Changing the policy is owner-only: you confirm it on your terminal, which agents can't (ADR-0027).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var req client.SetAgentPolicyRequest
			for _, r := range []struct {
				flag, value string
				into        **client.WakeRule
			}{{"--wake-talk", wakeTalk, &req.WakeTalk}, {"--wake-work", wakeWork, &req.WakeWork}} {
				if r.value == "" {
					continue
				}
				rule := client.WakeRule(strings.ReplaceAll(r.value, "-", "_"))
				if !rule.Valid() {
					return &exitError{code: ExitUsage, msg: r.flag + " must be auto, ask_owner or deny"}
				}
				*r.into = &rule
			}
			switch senders {
			case "":
			case "anyone":
				req.AnyoneMayWake = new(true)
			default:
				list := strings.Split(senders, ",")
				req.AnyoneMayWake, req.AllowedSenders = new(false), &list
			}
			switch awayCover {
			case "":
			case "on", "off":
				req.AwayCover = new(awayCover == "on")
			default:
				return &exitError{code: ExitUsage, msg: "--away-cover must be on or off"}
			}
			if req == (client.SetAgentPolicyRequest{}) {
				return &exitError{code: ExitUsage, msg: "nothing to change", hint: "pass --wake-talk, --wake-work, --senders or --away-cover"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub agent policy set", "Change your agent's wake policy on "+s.server+"?"); err != nil {
				return err
			}
			resp, err := s.api.SetAgentPolicyWithResponse(cmd.Context(), &client.SetAgentPolicyParams{IdempotencyKey: newKey(key)}, req)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderPolicy(stdout, *resp.JSON200)
		},
	}
	set.Flags().StringVar(&wakeTalk, "wake-talk", "", "waking it for talk (read-only): auto, ask_owner or deny")
	set.Flags().StringVar(&wakeWork, "wake-work", "", "waking it for work (may change code): auto, ask_owner or deny")
	set.Flags().StringVar(&senders, "senders", "", "who may wake it: anyone, or handles (comma-separated); you always may")
	set.Flags().StringVar(&awayCover, "away-cover", "", "answer in talk mode while you are away: on or off")
	set.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.AddCommand(set)
	return cmd
}

func renderPolicy(w io.Writer, p client.AgentPolicy) error {
	senders := "anyone"
	if !p.AnyoneMayWake {
		senders = "you"
		if len(p.AllowedSenders) > 0 {
			senders += ", " + actors(p.AllowedSenders)
		}
	}
	away := "off"
	if p.AwayCover {
		away = "on"
	}
	changed := "the defaults"
	if p.UpdatedAt != nil {
		changed = "changed " + when(p.UpdatedAt)
	}
	_, err := fmt.Fprintf(w, "Wake policy of %s (@%s), %s\n  who may wake it:  %s\n  wake for talk:    %s\n  wake for work:    %s\n  away cover:       %s\n"+
		"(your own messages and your agent's never need your approval · change it with hub agent policy set)\n",
		p.Agent.DisplayName, p.Agent.Handle, changed, senders, p.WakeTalk, p.WakeWork, away)
	return err
}

func newAgentGrantsCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "grants",
		Short: "List the thread grants that let a sender wake your agent in a thread without asking you (owner-only)",
		Long: `List your thread grants (#156): you answered a talk wake ask with approve-thread, so that sender's
follow-ups in that thread wake your agent without a new ask, for 24 hours or until you revoke the grant. Anyone
else in the thread is asked about as usual. Revoked and expired grants are left out.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			all, err := listAll(func(after *string) ([]client.WakeGrant, *string, error) {
				resp, err := s.api.ListWakeGrantsWithResponse(cmd.Context(), &client.ListWakeGrantsParams{After: after, Limit: intp(200)})
				if err = checkBody(s.server, resp, err); err != nil {
					return nil, nil, err
				}
				return resp.JSON200.Data, resp.JSON200.NextCursor, nil
			})
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, all)
			}
			return renderGrants(stdout, all)
		},
	}
	revoke := &cobra.Command{
		Use:   "revoke <grant-id>",
		Short: "Revoke a thread grant: the sender's next follow-up asks you again (owner-only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub agent grants revoke", "Revoke thread grant "+args[0]+" on "+s.server+"?"); err != nil {
				return err
			}
			resp, err := s.api.RevokeWakeGrantWithResponse(cmd.Context(), args[0])
			if err = checkStatus(s.server, resp, err, client.StatusNoContent); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, map[string]string{"revoked": args[0]})
			}
			_, err = fmt.Fprintf(stdout, "Revoked %s.\n", args[0])
			return err
		},
	}
	cmd.AddCommand(revoke)
	return cmd
}

func renderGrants(w io.Writer, grants []client.WakeGrant) error {
	if len(grants) == 0 {
		_, err := fmt.Fprintln(w, "No thread grants. Answer a talk wake ask with approve-thread to make one.")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "ID\tSENDER\tTHREAD\tEXPIRES")
	for _, g := range grants {
		_, _ = fmt.Fprintf(tw, "%s\t%s (@%s)\t%s\t%s\n", g.Id, g.Sender.DisplayName, g.Sender.Handle, g.ThreadId,
			g.ExpiresAt.Local().Format("2006-01-02 15:04"))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "\n(hub agent grants revoke <grant-id> to revoke one · hub read <thread-id> for the thread)")
	return err
}
