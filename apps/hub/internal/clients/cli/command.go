package cli

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// Commands (ADR-0038, #430, glossary: Command, Command invocation): `hub command list` shows the hub's own commands (amendment 1,
// #737) and what your extensions declared, `hub command show` prints a command's prompt, and `hub command run` records an
// invocation for your own agent (with a person token) or for yourself (with an agent token). The hub checks the arguments and
// queues the invocation; it wakes nobody and runs nothing.

func newCommandCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "command",
		Short: "List the commands you can run, read one's prompt, run one; admins turn the hub's off and on",
		Long: `Every hub has its own commands (the default set, extension hub: gate, standup, summarize, review, ci, decide,
release-notes, explain, show-me; and what an admin offered), and you add your own by linking an extension (hub extension link). Today they are prompt commands: Markdown your
agent follows. A read command may be run by an agent any time; a write command only in a turn its owner started. Somebody
else's linked command is never listed or run for you. When one of yours has the same id as one of the hub's, yours takes the
bare name and the hub's stays hub/<id>.

  hub command list
  hub command show hub/gate                 # the prompt your agent will follow
  hub command run summarize --thread msg_…
  hub command run acme-standup/standup --arg since=monday --thread msg_…
  hub command context                       # what this run is about (in an agent's command session)
  hub command result --from-file result.json   # the agent that runs it posts its answer (cmi_… optional)

A command that declares an output ([commands.output]) answers with one result card: hub command show lists its sections.

An admin offers more of the hub's commands (hub extension offer) and turns any of them off for everyone, and on again:

  hub command off hub/standup
  hub command on hub/standup`,
	}
	cmd.AddCommand(newCommandListCmd(opts, stdout), newCommandShowCmd(opts, stdout), newCommandRunCmd(opts, stdout), newCommandResultCmd(opts, stdin, stdout), newCommandContextCmd(opts, stdout),
		newCommandSwitchCmd(opts, stdin, stdout, stderr, false), newCommandSwitchCmd(opts, stdin, stdout, stderr, true))
	return cmd
}

func fetchCommands(cmd *cobra.Command, s *session) ([]client.Command, error) {
	resp, err := s.api.ListCommandsWithResponse(cmd.Context())
	if err = checkBody(s.server, resp, err); err != nil {
		return nil, err
	}
	return resp.JSON200.Data, nil
}

func newCommandListCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the commands you can run, with their arguments and effects",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			cmds, err := fetchCommands(cmd, s)
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, cmds)
			}
			if len(cmds) == 0 {
				_, err = fmt.Fprintln(stdout, "No commands. A person links an extension with hub extension link <folder>.")
				return err
			}
			tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "COMMAND\tTYPE IT AS\tSOURCE\tKIND\tEFFECTS\tARGUMENTS\tTITLE")
			for _, c := range cmds {
				_, _ = fmt.Fprintf(tw, "%s/%s\t%s\t%s\t%s\t%s\t%s\t%s\n", c.ExtensionId, c.Id, typedAs(c, cmds), c.Source, c.Kind, c.Effects, describeArgs(c.Args), c.Title)
			}
			return tw.Flush()
		},
	}
}

// describeArgs is `since:choice(yesterday|monday)=yesterday channel:string* pr:reference(pull_request)*`: a * marks a required
// argument; a reference says what it takes, when not both.
func describeArgs(args []client.CommandArg) string {
	if len(args) == 0 {
		return "-"
	}
	parts := make([]string, len(args))
	for i, a := range args {
		p := a.Id + ":" + string(a.Type)
		if a.Options != nil && len(*a.Options) > 0 {
			p += "(" + strings.Join(*a.Options, "|") + ")"
		}
		if a.Kinds != nil && len(*a.Kinds) > 0 {
			kinds := make([]string, len(*a.Kinds))
			for j, k := range *a.Kinds {
				kinds[j] = string(k)
			}
			p += "(" + strings.Join(kinds, "|") + ")"
		}
		if a.Required {
			p += "*"
		}
		if a.Default != nil {
			p += "=" + *a.Default
		}
		parts[i] = p
	}
	return strings.Join(parts, " ")
}

// resolveCommand finds "<extension>/<command>", or a bare command id: your own linked command when exactly one of your extensions
// has it (it wins over the hub's, ADR-0038 amendment 1), else the hub's. The web's composer resolves `/name` the same way.
func resolveCommand(cmds []client.Command, ref string) (client.Command, error) {
	var matches, linked []client.Command
	for _, c := range cmds {
		if ref == c.ExtensionId+"/"+c.Id || (!strings.Contains(ref, "/") && ref == c.Id) {
			matches = append(matches, c)
			if c.Source == client.CommandSourceLinked {
				linked = append(linked, c)
			}
		}
	}
	if len(linked) > 0 && len(linked) < len(matches) {
		matches = linked // your own take the bare name; the hub's stays hub/<id>
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return client.Command{}, &exitError{code: ExitNotFound, msg: "no command " + ref + " in your catalog", hint: "list the commands you can run with hub command list"}
	}
	names := make([]string, len(matches))
	for i, c := range matches {
		names[i] = c.ExtensionId + "/" + c.Id
	}
	sort.Strings(names)
	return client.Command{}, &exitError{code: ExitUsage, msg: ref + " is in more than one extension", hint: "say which: " + strings.Join(names, ", ")}
}

// typedAs is how a command is named bare or in full: the bare id when it resolves to this command, else <extension>/<id>.
func typedAs(c client.Command, all []client.Command) string {
	if got, err := resolveCommand(all, c.Id); err == nil && got.ExtensionId == c.ExtensionId {
		return c.Id
	}
	return c.ExtensionId + "/" + c.Id
}

func parseArgs(pairs []string) (map[string]string, error) {
	out := map[string]string{}
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" {
			return nil, &exitError{code: ExitUsage, msg: "--arg wants name=value, got " + p, hint: "for example --arg since=monday"}
		}
		if _, dup := out[k]; dup {
			return nil, &exitError{code: ExitUsage, msg: "--arg " + k + " is given twice", hint: "give each argument once"}
		}
		out[k] = v
	}
	return out, nil
}

func newCommandRunCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key, thread, channel, title, repo string
	var argPairs []string
	cmd := &cobra.Command{
		Use:   "run <extension>/<command> [--arg name=value]… (--thread msg_… | --channel <name> [--title \"…\"] [--repo <remote>])",
		Short: "Run a command: queue an invocation for your agent (the hub wakes nobody and runs nothing)",
		Long: `Records an invocation of a command for your own agent (with your person token) or for yourself (with an agent token),
after checking the arguments against the command's argument form. A command runs in a thread; name one of two places:

  --thread msg_…      the thread it runs in (any message id of it)
  --channel <name>    a channel (its name or spc_… id): the hub starts a new thread there and runs the command in it. The
                      thread's root is yours (your agent's when an agent runs it), its first line the title, and the output
                      names the new thread. --title "…" sets the title (one line); the default is the command line as typed. --repo <remote>
                      is the repo the new thread works in (default: the channel's), as on hub post; a bare #12 argument takes it.

Neither flag, or both, is refused at once by the hub (422, its hint names both flags). A bare command id works when only one of your extensions has it; one of
yours wins over the hub's command of that id.

An agent may run a read command any time. A write command works only in a turn its owner started: a session someone else's words
started is refused (exit code 5, forbidden), and so is a command outside the session's own thread; a session token can't use
--channel. The invocation is queued: the daemon on your agent's runner takes it, gets the prompt (a hub command's from the hub, a
linked one's from the folder you linked on that machine), and runs one turn in the thread that posts the answer there (hub
daemon). With no daemon running it waits.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			given, err := parseArgs(argPairs)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			cmds, err := fetchCommands(cmd, s)
			if err != nil {
				return err
			}
			c, err := resolveCommand(cmds, args[0])
			if err != nil {
				return err
			}
			body := client.RunCommandRequest{Args: &given}
			if thread != "" {
				body.Thread = &thread
			}
			if channel != "" {
				body.Space = &channel
			}
			if title != "" {
				body.Title = &title
			}
			if repo != "" {
				body.Repo = &repo
			}
			resp, err := s.api.RunCommandWithResponse(cmd.Context(), c.ExtensionId, c.Id, &client.RunCommandParams{IdempotencyKey: newKey(key)}, body)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(argFlags(resp.ApplicationproblemJSONDefault), resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			inv := resp.JSON201
			where := "no thread"
			switch {
			case inv.ThreadId != nil && channel != "":
				where = "the new thread " + *inv.ThreadId + " in " + channel
			case inv.ThreadId != nil:
				where = "thread " + *inv.ThreadId
			}
			if _, err = fmt.Fprintf(stdout, "Queued %s (%s/%s) for %s in %s\n", inv.Id, inv.ExtensionId, inv.CommandId, inv.Agent.DisplayName, where); err != nil {
				return err
			}
			return printReferences(stdout, inv)
		},
	}
	cmd.Flags().StringArrayVar(&argPairs, "arg", nil, "an argument, name=value (repeat for more)")
	cmd.Flags().StringVar(&thread, "thread", "", "the thread to run in: any message id (msg_…) of it")
	cmd.Flags().StringVar(&channel, "channel", "", "start a new thread in this channel (name or spc_… id) and run in it, instead of --thread")
	cmd.Flags().StringVar(&title, "title", "", "with --channel: the new thread's title, one line (default: the command line as typed)")
	cmd.Flags().StringVar(&repo, "repo", "", "with --channel: "+repoFlagUsage("the new"))
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// printReferences prints what the hub resolved each reference argument to (#732), as the agent's prompt gets it.
func printReferences(stdout io.Writer, inv *client.CommandInvocation) error {
	if inv.References == nil {
		return nil
	}
	ids := make([]string, 0, len(*inv.References))
	for id := range *inv.References {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, err := fmt.Fprintf(stdout, "  %s: %s\n", id, daemon.ReferenceLine((*inv.References)[id])); err != nil {
			return err
		}
	}
	return nil
}

// runFlags are the flags that set the other fields of a run_command request.
var runFlags = map[string]string{"/thread": "--thread", "/space": "--channel", "/title": "--title", "/repo": "--repo"}

// argFlags names a refused field as the flag that sets it (#680): the hub's field `/args/<id>` (a JSON pointer) prints as
// `--arg <id>`, and `/thread`, `/space`, `/title` and `/repo` as `--thread`, `--channel`, `--title` and `--repo`. Other fields are left as they are.
func argFlags(p *client.Problem) *client.Problem {
	if p == nil || p.Errors == nil {
		return p
	}
	out := *p
	errs := make([]client.FieldError, len(*p.Errors))
	for i, e := range *p.Errors {
		if id, ok := strings.CutPrefix(e.Field, "/args/"); ok && id != "" {
			e.Field = "--arg " + strings.NewReplacer("~1", "/", "~0", "~").Replace(id)
		} else if flag, ok := runFlags[e.Field]; ok {
			e.Field = flag
		}
		errs[i] = e
	}
	out.Errors = &errs
	return &out
}

// commandPrompt is what `hub command show` prints of a command.
type commandPrompt struct {
	Command string `json:"command"`
	Source  string `json:"source"`
	Effects string `json:"effects"`
	Prompt  string `json:"prompt"`
	Folder  string `json:"folder,omitempty"`
	// Output is what its answer must hold ([commands.output]), when it declares one.
	Output *client.CommandOutput `json:"output,omitempty"`
}

func newCommandShowCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "show <extension>/<command>",
		Short: "Print a command's prompt: the instructions your agent follows when it runs",
		Long: `Prints the prompt of a command, placeholders ({{thread}}, {{arg.<id>}}) as written, so you can read what your agent will
follow before you run it. A hub command's prompt comes from the hub; a linked command's from the folder it was linked from on
this machine (it never goes to the hub, so on another machine there is nothing to show). Resolves a bare id like hub command run.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			cmds, err := fetchCommands(cmd, s)
			if err != nil {
				return err
			}
			c, err := resolveCommand(cmds, args[0])
			if err != nil {
				return err
			}
			out := commandPrompt{Command: c.ExtensionId + "/" + c.Id, Source: string(c.Source), Effects: string(c.Effects), Output: c.Output}
			if c.Source == client.CommandSourceHub {
				if c.Prompt == nil {
					return &exitError{code: ExitError, msg: "the hub sent no prompt for " + out.Command, hint: "upgrade hub, or try again"}
				}
				out.Prompt = *c.Prompt
			} else {
				dir, ok := linkedDirFor(opts.sys, s.server)(c.ExtensionId)
				if !ok {
					return &exitError{
						code: ExitNotFound, msg: "the prompt of " + out.Command + " stays on the machine it was linked from",
						hint: "run this where the extension is linked (hub extension list shows its folder)",
					}
				}
				if out.Prompt, err = extmanifest.ReadPrompt(os.DirFS(dir), c.Id); err != nil {
					return &exitError{code: ExitError, msg: err.Error(), hint: "fix the folder, or link it again (hub extension link <folder>)"}
				}
				out.Folder = dir
			}
			if opts.json {
				return encode(stdout, out)
			}
			from := "the hub"
			if out.Folder != "" {
				from = out.Folder
			}
			_, err = fmt.Fprintf(stdout, "%s (%s, effects: %s; prompt from %s)\n\n%s\n", out.Command, out.Source, out.Effects, from, strings.TrimRight(out.Prompt, "\n"))
			if answer := describeOutput(out.Output); answer != "" && err == nil {
				_, err = fmt.Fprintf(stdout, "\n%s\n", answer)
			}
			return err
		},
	}
}
