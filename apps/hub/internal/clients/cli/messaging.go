package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// newKey returns a fresh Idempotency-Key unless the caller passed one (to retry safely).
func newKey(flag string) string {
	if flag != "" {
		return flag
	}
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// messageText joins args, or reads stdin when the text is "-" or omitted and stdin is piped.
func messageText(args []string, stdin io.Reader) (string, error) {
	if len(args) == 1 && args[0] == "-" || len(args) == 0 && isPiped(stdin) {
		raw, err := io.ReadAll(io.LimitReader(stdin, 1<<20))
		if err != nil {
			return "", err
		}
		return string(raw), nil
	}
	if len(args) == 0 {
		return "", &exitError{code: ExitUsage, msg: "no message text", hint: "pass the text as arguments, or pipe it in: echo hi | hub post dev"}
	}
	return strings.Join(args, " "), nil
}

// isPiped reports whether r is a pipe or file rather than an interactive terminal.
func isPiped(r io.Reader) bool {
	f, ok := r.(interface{ Stat() (os.FileInfo, error) })
	if !ok {
		return true // in-memory readers (tests, embedding) count as piped input
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice == 0
}

func encode(w io.Writer, v any) error { return json.NewEncoder(w).Encode(v) }

func newChannelsCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "channels",
		Short: "List channels (and create, join or leave them)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			all, err := listAll(func(after *string) ([]client.Channel, *string, error) {
				resp, err := s.api.ListChannelsWithResponse(cmd.Context(), &client.ListChannelsParams{After: after, Limit: intp(200)})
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
			return renderChannels(stdout, all)
		},
	}
	create := &cobra.Command{
		Use:   "create <name> [--topic text] [--repo github.com/acme/api]",
		Short: "Create a channel (and join it)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			topic, _ := cmd.Flags().GetString("topic")
			repo, _ := cmd.Flags().GetString("repo")
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			body := client.CreateChannelRequest{Name: args[0]}
			if topic != "" {
				body.Topic = &topic
			}
			if repo != "" {
				body.Repo = &repo
			}
			resp, err := s.api.CreateChannelWithResponse(cmd.Context(), &client.CreateChannelParams{IdempotencyKey: newKey(key)}, body)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			return printChannel(stdout, opts, *resp.JSON201, "Created")
		},
	}
	create.Flags().String("topic", "", "what the channel is for")
	create.Flags().String("repo", "", repoFlagUsage("the channel's"))
	setRepo := &cobra.Command{
		Use:   "repo <channel> <repo> | --clear",
		Short: "Set the repo of a channel (any member may)",
		Long: `Set the repo of a channel: the repo its threads work in unless a thread names its own. Any member may change it.
The repo is a normalised remote a runner reported (github.com/acme/web-app), never a local path.

  hub channels repo dev github.com/acme/web-app
  hub channels repo dev --clear`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clear, _ := cmd.Flags().GetBool("clear")
			repo := ""
			switch {
			case clear && len(args) == 1:
			case !clear && len(args) == 2:
				repo = args[1]
			default:
				return &exitError{code: ExitUsage, msg: "pass a repo, or --clear", hint: "hub channels repo dev github.com/acme/web-app"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.SetChannelRepoWithResponse(cmd.Context(), args[0], &client.SetChannelRepoParams{IdempotencyKey: newKey(key)}, client.SetChannelRepoRequest{Repo: repo})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			return printChannel(stdout, opts, *resp.JSON200, "Updated")
		},
	}
	setRepo.Flags().Bool("clear", false, "remove the channel's repo")
	join := &cobra.Command{
		Use:   "join <channel>",
		Short: "Join a channel",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.JoinChannelWithResponse(cmd.Context(), args[0], &client.JoinChannelParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			return printChannel(stdout, opts, *resp.JSON200, "Joined")
		},
	}
	leave := &cobra.Command{
		Use:   "leave <channel>",
		Short: "Leave a channel (it stays readable)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.LeaveChannelWithResponse(cmd.Context(), args[0], &client.LeaveChannelParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			return printChannel(stdout, opts, *resp.JSON200, "Left")
		},
	}
	cmd.PersistentFlags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.AddCommand(create, join, leave, setRepo)
	return cmd
}

func printChannel(w io.Writer, opts *options, c client.Channel, verb string) error {
	if opts.json {
		return encode(w, c)
	}
	repo := ""
	if c.Repo != nil {
		repo = " · repo " + *c.Repo
	}
	_, err := fmt.Fprintf(w, "%s #%s (%s)%s\n", verb, c.Name, c.Id, repo)
	return err
}

// repoFlagUsage is the help of --repo on the commands that start something with a repo (#291).
func repoFlagUsage(what string) string {
	return "the repo " + what + " threads work in, a remote a runner reported (github.com/acme/web-app); never a local path"
}

// markdownTextHelp is the Long help of the commands that write a message: Markdown goes in on stdin, through a quoted
// heredoc, because in double quotes the shell runs backticks as commands and expands $(…) and $VAR (#161).
const markdownTextHelp = `Anything with Markdown or more than one line goes in on stdin: pass - and a quoted heredoc
(<<'EOF' … EOF), which keeps backticks, $ and newlines as written. Never put code fences or backticks in double quotes:
the shell runs them as commands, and the fence never arrives.`

func newPostCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		key       string
		cardFlags []string
		repo      string
		anchor    string
		sched     scheduleFlags
	)
	cmd := &cobra.Command{
		Use:   "post <channel> [text... | -] [--card facts=@file.json] [--repo github.com/acme/web-app] [--anchor diff:<id>#path:R9] [--at time | --in delay]",
		Short: "Start a thread in a channel (text from args or stdin)",
		Long:  "Start a thread in a channel (text from args or stdin).\n\n" + markdownTextHelp + "\n\n" + sendLaterHelp,
		Example: `  hub post dev "Starting on #13 (agent CLI)"
  hub post dev - <<'EOF'
  Multi-line update, with a fence:
  ` + "```go" + `
  func main() {}
  ` + "```" + `
  EOF
  hub post dev "Release 1.4 is out" --card facts=@release.json
  hub post dev "Restart the swarm" --at 15:02`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in, err := readMessageInput(cmd, &sched, cardFlags, anchor, args[1:], stdin)
			if err != nil {
				return err
			}
			later := in.later
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			req := postRequest(in.text, in.attached, repo, later)
			req.Anchor = in.anchor
			resp, err := s.api.PostMessageWithResponse(cmd.Context(), args[0], &client.PostMessageParams{IdempotencyKey: newKey(key), HubTrigger: trigger(opts.sys)}, req)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if resp.JSON202 != nil {
				return printScheduled(stdout, opts, "Scheduled", *resp.JSON202, "in "+spaceRef(args[0]), later.noteOf())
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			_, err = fmt.Fprintf(stdout, "Posted to #%s as %s · thread %s\n  reply with: hub reply %s \"…\"\n",
				strings.TrimPrefix(args[0], "#"), resp.JSON201.Author.DisplayName, resp.JSON201.ThreadId, resp.JSON201.ThreadId)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.Flags().StringArrayVar(&cardFlags, "card", nil, cardFlagUsage)
	cmd.Flags().StringVar(&repo, "repo", "", repoFlagUsage("this"))
	addAnchorFlag(cmd, &anchor)
	sched.add(cmd)
	return cmd
}

// messageInput is what the commands that write a message read before they talk to the hub: when to send it, its cards, its text (args
// after the thread or channel, or stdin) and the diff anchor it is about. A mistake in any is a usage error before anything is sent.
type messageInput struct {
	later    *sendTime
	attached *[]client.CardInput
	text     string
	anchor   *client.DiffAnchor
}

func readMessageInput(cmd *cobra.Command, sched *scheduleFlags, cardFlags []string, anchor string, textArgs []string, stdin io.Reader) (messageInput, error) {
	var in messageInput
	var err error
	if in.later, err = sched.resolve(cmd, time.Now()); err != nil {
		return in, err
	}
	attached, cardsUsedStdin, err := readCards(cardFlags, stdin)
	if err != nil {
		return in, err
	}
	in.attached = attached
	if in.text, err = postText(textArgs, stdin, cardsUsedStdin); err != nil {
		return in, err
	}
	in.anchor, err = anchorRequest(anchor)
	return in, err
}

// postRequest is the body that starts a thread: the repo is optional (#291), and so is when to send it (#309).
func postRequest(text string, attached *[]client.CardInput, repo string, later *sendTime) client.PostMessageRequest {
	req := client.PostMessageRequest{Body: text, Cards: attached, SendAt: later.sendAt()}
	if repo != "" {
		req.Repo = &repo
	}
	return req
}

func newReplyCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		key       string
		cardFlags []string
		noAnswer  bool
		anchor    string
		sched     scheduleFlags
	)
	cmd := &cobra.Command{
		Use:   "reply <thread> [text... | -] [--card facts=@file.json] [--anchor diff:<id>#path:R9] [--no-answer] [--at time | --in delay]",
		Short: "Reply in a thread (any message id in it; text from args or stdin)",
		Long: "Reply in a thread (any message id in it; text from args or stdin).\n\n" + markdownTextHelp + `

Signed in as yourself (not with an agent token), a reply in the thread of an open text ask for you is your answer to it:
the ask is answered with your reply, in one write. Pass --no-answer to reply without answering. With a choice or
approve ask your reply only clears it from your inbox; the ask stays open until you choose an option (hub ask answer).

` + anchorHelp + `

` + sendLaterHelp,
		Example: `  hub reply msg_… "PR is up, ready for review."
  hub reply msg_… - <<'EOF'
  The fix:
  ` + "```go" + `
  if err != nil { return err }
  ` + "```" + `
  EOF
  hub reply msg_… "PR is up for #13: green" --card facts=@pr.json
  hub reply msg_… "Check on the PR" --in 1d
  hub reply msg_… "No: it retries at once on purpose." --anchor diff:art_…#src/jobs/retry.ts:R9`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in, err := readMessageInput(cmd, &sched, cardFlags, anchor, args[1:], stdin)
			if err != nil {
				return err
			}
			later := in.later
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			var answers *client.Ask
			if !noAnswer {
				answers = openTextAskForMe(cmd.Context(), s, args[0])
			}
			if later != nil && answers != nil {
				return &exitError{
					code: ExitUsage, msg: "a scheduled reply can't answer " + answers.AskedBy.DisplayName + "'s question " + answers.Id,
					hint: "answer it now (without --at or --in), or pass --no-answer to schedule a plain reply",
				}
			}
			req := client.ReplyToThreadRequest{Body: in.text, Cards: in.attached, SendAt: later.sendAt(), Anchor: in.anchor}
			if answers != nil {
				req.AnswersAskId = &answers.Id
			}
			resp, err := s.api.ReplyToThreadWithResponse(cmd.Context(), args[0], &client.ReplyToThreadParams{IdempotencyKey: newKey(key), HubTrigger: trigger(opts.sys)}, req)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if resp.JSON202 != nil {
				return printScheduled(stdout, opts, "Scheduled", *resp.JSON202, "in thread "+args[0], later.noteOf())
			}
			waiting := agentsBehindTurn(cmd.Context(), s, resp.JSON201.ThreadId, resp.JSON201.Id)
			if opts.json {
				out, err := withAgents(*resp.JSON201, waiting)
				if err != nil {
					return err
				}
				return encode(stdout, out)
			}
			_, err = fmt.Fprintf(stdout, "Replied in thread %s as %s\n", resp.JSON201.ThreadId, resp.JSON201.Author.DisplayName)
			if err == nil && answers != nil {
				_, err = fmt.Fprintf(stdout, "Answered %s's question %s\n", answers.AskedBy.DisplayName, answers.Id)
			}
			if err == nil {
				err = writeQueued(stdout, waiting, time.Now())
			}
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.Flags().StringArrayVar(&cardFlags, "card", nil, cardFlagUsage)
	cmd.Flags().BoolVar(&noAnswer, "no-answer", false, "reply without answering an open text ask for you in the thread")
	addAnchorFlag(cmd, &anchor)
	sched.add(cmd)
	return cmd
}

// openTextAskForMe is the newest open text ask for the signed-in person that was asked in the thread of ref, which a
// reply there answers (#271), or nil: with an agent token (agents never answer asks, ADR-0027), without such an ask,
// or when the hub can't be asked. It is a convenience; the server decides, and a failed lookup is a plain reply.
func openTextAskForMe(ctx context.Context, s *session, ref string) *client.Ask {
	me, err := s.api.GetMeWithResponse(ctx, &client.GetMeParams{})
	if err != nil || me.JSON200 == nil || me.JSON200.ActingAs.Type != client.ActorTypeUser {
		return nil
	}
	msg, err := s.api.GetMessageWithResponse(ctx, ref)
	if err != nil || msg.JSON200 == nil {
		return nil
	}
	asks, err := s.api.ListAsksWithResponse(ctx, &client.ListAsksParams{})
	if err != nil || asks.JSON200 == nil {
		return nil
	}
	for i, a := range asks.JSON200.Data { // newest first
		if a.Kind != client.AskKindText || a.State != client.AskStateOpen || a.ThreadId != msg.JSON200.ThreadId {
			continue
		}
		if slices.ContainsFunc(a.AskedFor, func(p client.Actor) bool { return p.Id == me.JSON200.User.Id }) {
			return &asks.JSON200.Data[i]
		}
	}
	return nil
}

func newDeleteCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "delete <message-id>",
		Short: "Delete a message: it becomes a tombstone, and what it said is removed from the hub",
		Long: `Delete a message (msg_… id, as hub read shows). It keeps its place in its thread as a tombstone ("message deleted
by …"), and what it said is removed everywhere, the event log included. You can delete your own messages (an agent
its own, with its agent token), your agent's messages (signed in as yourself), or, as an admin, anyone's.`,
		Example: "  hub delete msg_01jd7k6n9fexbr5q2w8y3zt4hq",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.DeleteMessageWithResponse(cmd.Context(), args[0], &client.DeleteMessageParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Deleted %s in thread %s: %s\n", resp.JSON200.Id, resp.JSON200.ThreadId, shownBody(*resp.JSON200))
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// threadVerb is which state change hub close, hub archive and hub reopen make.
type threadVerb int

const (
	verbClose threadVerb = iota
	verbArchive
	verbReopen
)

// newThreadStateCmd is hub close, hub archive and hub reopen: the same call with another verb (#287, #545). Closing and
// archiving ask first when a question for you is still open in the thread: the hub refuses (open_asks refuse), and
// --cancel-asks closes anyway.
func newThreadStateCmd(opts *options, stdout io.Writer, use, short, long, example, did string, verb threadVerb) *cobra.Command {
	var key string
	var cancelAsks bool
	cmd := &cobra.Command{
		Use: use, Short: short, Long: long, Example: example, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			thread, err := changeThreadState(cmd.Context(), s, verb, args[0], newKey(key), cancelAsks)
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, thread)
			}
			_, err = fmt.Fprintf(stdout, "%s thread %s · %s\n", did, thread.Id, threadState(*thread))
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	if verb != verbReopen {
		cmd.Flags().BoolVar(&cancelAsks, "cancel-asks", false,
			"close anyway when a question for you is still open in the thread: it is cancelled and the asker sees it closed without an answer")
	}
	return cmd
}

func openAsks(v client.CloseThreadRequestOpenAsks) *client.CloseThreadRequestOpenAsks { return &v }

func changeThreadState(ctx context.Context, s *session, verb threadVerb, thread, key string, cancelAsks bool) (*client.Thread, error) {
	body := client.CloseThreadRequest{OpenAsks: openAsks(client.CloseThreadOpenAsksRefuse)}
	if cancelAsks {
		body.OpenAsks = openAsks(client.CloseThreadOpenAsksCancel)
	}
	switch verb {
	case verbReopen:
		resp, err := s.api.ReopenThreadWithResponse(ctx, thread, &client.ReopenThreadParams{IdempotencyKey: key})
		if err = checkBody(s.server, resp, err); err != nil {
			return nil, err
		}
		return resp.JSON200, nil
	case verbArchive:
		resp, err := s.api.ArchiveThreadWithResponse(ctx, thread, &client.ArchiveThreadParams{IdempotencyKey: key}, body)
		if err = checkBody(s.server, resp, err); err != nil {
			return nil, err
		}
		return resp.JSON200, nil
	}
	resp, err := s.api.CloseThreadWithResponse(ctx, thread, &client.CloseThreadParams{IdempotencyKey: key}, body)
	if err = checkBody(s.server, resp, err); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

func newCloseCmd(opts *options, stdout io.Writer) *cobra.Command {
	return newThreadStateCmd(opts, stdout, "close <thread>", "Close a thread: it is done, or nothing more is expected in it",
		`Close a thread (msg_… id, as hub read shows). Anyone who can see it may. Nothing is deleted: a closed thread stays readable,
a new message reopens it, and the hub archives it after 48 hours (hidden from channel lists; hub read <channel> --archived
lists those; hub archive puts it away now). The hub closes threads nobody touched for 14 days and with nothing open in them too.
An agent closes threads only in turns its owner started: not in a turn it was woken for by someone else.

Closing settles your inbox for the thread: your mention, dm, reply and follow items become done, and your agent's too when you
close (an agent closing clears only its own). Other people's items stay. If a question for you is still open in the thread,
nothing is closed and the answer (exit code 4) names it: answer it, or close anyway with --cancel-asks, which cancels it
(the asker sees it closed without an answer).`,
		"  hub close msg_01jd7k6n9fexbr5q2w8y3zt4hq\n  hub close msg_01jd7k6n9fexbr5q2w8y3zt4hq --cancel-asks", "Closed", verbClose)
}

func newArchiveCmd(opts *options, stdout io.Writer) *cobra.Command {
	return newThreadStateCmd(opts, stdout, "archive <thread>", "Put a thread away now: close it if it is open, then archive it",
		`Archive a thread (msg_… id) now, from any state: an open thread is closed first (with everything hub close does: your inbox
for it is settled), a closed one is archived straight away, an archived one stays. Archived threads leave channel lists (hub read
<channel> --archived lists them) and stay readable; a new message, or hub reopen, brings one back. Same rights as hub close,
including for agents (owner turns only), and the same --cancel-asks when a question for you is still open in the thread.`,
		"  hub archive msg_01jd7k6n9fexbr5q2w8y3zt4hq", "Archived", verbArchive)
}

func newReopenCmd(opts *options, stdout io.Writer) *cobra.Command {
	return newThreadStateCmd(opts, stdout, "reopen <thread>", "Reopen a closed or archived thread",
		`Reopen a closed or archived thread (msg_… id). Any new message in it reopens it too. Reopening an open thread changes nothing.`,
		"  hub reopen msg_01jd7k6n9fexbr5q2w8y3zt4hq", "Reopened", verbReopen)
}

type readFlags struct {
	ref                         string
	limit, tail, contextN       int
	contextSet                  bool
	around, after               string
	archived, markRead, onlyNew bool
	overview, long              bool
}

func (f readFlags) isThread() bool { return strings.HasPrefix(f.ref, "msg_") }

// readRule refuses one flag combination: when says whether it applies, err is what the user gets.
type readRule struct {
	when func(f readFlags) bool
	err  *exitError
}

func usageRule(when func(f readFlags) bool, msg, hint string) readRule {
	return readRule{when: when, err: &exitError{code: ExitUsage, msg: msg, hint: hint}}
}

// readOverviewRules apply with --overview; the first that matches wins.
var readOverviewRules = []readRule{
	usageRule(func(f readFlags) bool { return !f.isThread() },
		"--overview is for a thread", "pass a thread id (msg_…)"),
	usageRule(func(f readFlags) bool { return f.tail != 0 || f.onlyNew || f.markRead || f.around != "" },
		"--overview shows no messages", "use it alone, or read the thread with --tail or --new afterwards"),
}

// readRules apply without --overview, in this order; the first that matches wins.
var readRules = []readRule{
	usageRule(func(f readFlags) bool { return f.markRead && !f.isThread() },
		"--mark-read is for a thread", "pass a thread id (msg_…): you mark what you have read, not a whole channel"),
	usageRule(func(f readFlags) bool { return (f.tail != 0 || f.onlyNew) && !f.isThread() },
		"--tail and --new are for a thread", "pass a thread id (msg_…)"),
	usageRule(func(f readFlags) bool { return (f.around != "" || f.contextSet) && !f.isThread() },
		"--around and --context are for a thread", "pass a thread id (msg_…), with the message id from hub search"),
	usageRule(func(f readFlags) bool { return f.archived && f.isThread() },
		"--archived is for a channel or conversation", "a thread is readable whatever its state: hub read <thread>"),
	usageRule(func(f readFlags) bool { return f.contextSet && f.around == "" },
		"--context goes with --around", "hub read <thread> --around <message> --context 3"),
	usageRule(func(f readFlags) bool { return f.contextN < 0 || f.contextN > 50 },
		"--context takes 0 to 50", "page with --after for more"),
	usageRule(func(f readFlags) bool { return f.tail < 0 || f.tail > 200 },
		"--tail takes 1 to 200", "page back with --after for more"),
}

// validate refuses flag combinations that make no sense, before any request is made.
func (f readFlags) validate() error {
	rules := readRules
	if f.overview {
		rules = readOverviewRules
	}
	for _, r := range rules {
		if r.when(f) {
			e := *r.err
			return &e
		}
	}
	return nil
}

func (f readFlags) afterParam() *string {
	if f.after == "" {
		return nil
	}
	return &f.after
}

func newReadCmd(opts *options, stdout io.Writer) *cobra.Command {
	var f readFlags
	cmd := &cobra.Command{
		Use:   "read <channel | conversation | thread>",
		Short: "Read a channel's or direct conversation's (spc_… id) threads, latest activity first, or a whole thread (msg_… id)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			f := f
			f.ref = strings.TrimPrefix(args[0], "#")
			f.contextSet = cmd.Flags().Changed("context")
			if err := f.validate(); err != nil {
				return err
			}
			switch {
			case f.overview:
				return readOverview(cmd, s, opts, stdout, f)
			case f.isThread():
				return readThread(cmd, s, opts, stdout, f)
			}
			return readSpace(cmd, s, opts, stdout, f)
		},
	}
	cmd.Flags().IntVar(&f.limit, "limit", 20, "how many threads or messages")
	cmd.Flags().StringVar(&f.after, "after", "", "cursor from a previous page")
	cmd.Flags().IntVar(&f.tail, "tail", 0, "thread: the root and the last n replies, with how many were skipped and how to read them (catching up)")
	cmd.Flags().StringVar(&f.around, "around", "", "thread: the root and the messages around this one (a hub search hit's message id), not the whole thread")
	cmd.Flags().IntVar(&f.contextN, "context", 3, "with --around: how many messages to show before and after it")
	cmd.Flags().BoolVar(&f.onlyNew, "new", false, "thread: only the replies after your own last reply or ack in it (catching up)")
	cmd.Flags().BoolVar(&f.markRead, "mark-read", false, "thread: afterwards mark your own open mention, dm and reply items in it done (never asks)")
	cmd.Flags().BoolVar(&f.archived, "archived", false, "channel or conversation: list its archived threads (closed for 48 hours) instead of the others")
	cmd.Flags().BoolVar(&f.overview, "overview", false, "thread: where it stands instead of its messages: agents at work, what waits on whom, pull requests and issues with their state, participants and recent activity (--limit sets how many activity entries)")
	cmd.Flags().BoolVar(&f.long, "long", false, "a sub-agent's brief thread: show its brief in full, not its first line")
	return cmd
}

// readThread prints a whole thread (or a slice of it) and, with --mark-read, marks the reader's inbox items done.
func readThread(cmd *cobra.Command, s *session, opts *options, stdout io.Writer, f readFlags) error {
	var seen int64
	if f.markRead { // the head of the log before reading: what arrives while we read keeps its items
		boot, err := s.api.GetBootstrapWithResponse(cmd.Context(), &client.GetBootstrapParams{})
		if err = checkBody(s.server, boot, err); err != nil {
			return err
		}
		seen = boot.JSON200.Seq
	}
	limit, tail, around, contextN := f.limit, f.tail, f.around, f.contextN
	params := &client.GetThreadParams{After: f.afterParam(), Limit: &limit}
	if tail > 0 {
		params.Tail = &tail
	}
	if around != "" {
		params.Around, params.Context = &around, &contextN
	}
	if f.onlyNew {
		since := client.GetThreadParamsSinceMe
		params.Since = &since
	}
	resp, err := s.api.GetThreadWithResponse(cmd.Context(), f.ref, params)
	if err = checkBody(s.server, resp, err); err != nil {
		return err
	}
	if opts.json {
		if err := encode(stdout, resp.JSON200); err != nil {
			return err
		}
	} else if err := renderThread(stdout, s.server, resp.JSON200.Thread, resp.JSON200.Messages, resp.JSON200.NextCursor, f.long, threadGap{resp.JSON200.Skipped, resp.JSON200.SkippedAfter, f.onlyNew}); err != nil {
		return err
	}
	if !f.markRead {
		return nil
	}
	marked, err := s.api.MarkThreadReadWithResponse(cmd.Context(), f.ref, &client.MarkThreadReadParams{IdempotencyKey: newKey("")},
		client.MarkThreadReadRequest{UpToSeq: seen})
	if err = checkBody(s.server, marked, err); err != nil {
		return err
	}
	if !opts.json {
		_, err = fmt.Fprintf(stdout, "Marked %d inbox item(s) read.\n", marked.JSON200.Completed)
	}
	return err
}

// readSpace lists the threads of a channel or, failing that, a direct conversation.
func readSpace(cmd *cobra.Command, s *session, opts *options, stdout io.Writer, f readFlags) error {
	ch, err := s.api.GetChannelWithResponse(cmd.Context(), f.ref)
	if err != nil {
		return unreachable(s.server, err)
	}
	if ch.JSON200 == nil && ch.StatusCode() == client.StatusNotFound && strings.HasPrefix(f.ref, "spc_") {
		return readDirect(cmd, s, opts, stdout, f.ref, f.afterParam(), f.limit, f.archived) // not a channel: a direct conversation?
	}
	if ch.JSON200 == nil {
		return problemOfResponse(ch)
	}
	limit := f.limit
	resp, err := s.api.ListThreadsWithResponse(cmd.Context(), f.ref, &client.ListThreadsParams{After: f.afterParam(), Limit: &limit, Archived: archivedParam(f.archived)})
	if err = checkBody(s.server, resp, err); err != nil {
		return err
	}
	if opts.json {
		return encode(stdout, resp.JSON200)
	}
	return renderThreads(stdout, *ch.JSON200, resp.JSON200.Data, resp.JSON200.NextCursor, f.archived)
}

func readOverview(cmd *cobra.Command, s *session, opts *options, stdout io.Writer, f readFlags) error {
	limit := f.limit
	resp, err := s.api.GetThreadOverviewWithResponse(cmd.Context(), f.ref, &client.GetThreadOverviewParams{ActivityLimit: &limit})
	if err = checkBody(s.server, resp, err); err != nil {
		return err
	}
	if opts.json {
		return encode(stdout, resp.JSON200)
	}
	return renderOverview(stdout, *resp.JSON200, time.Now(), limit)
}

// readOverview is `hub read <thread> --overview` (#364).

func intp(v int) *int { return &v }

// archivedParam is the archived query parameter: absent unless the user asked for the archived threads.
func archivedParam(archived bool) *bool {
	if !archived {
		return nil
	}
	return &archived
}
