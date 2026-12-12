package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Commands (ADR-0038, #430, glossary: Command, Command invocation): `hub command list` shows what an extension declared, and
// `hub command run` records an invocation for your own agent (with a person token) or for yourself (with an agent token). The hub
// checks the arguments and queues the invocation; it wakes nobody and runs nothing.

func newCommandCmd(opts *options, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "command",
		Short: "List the commands of your extensions and run one",
		Long: `Commands come from the extensions you linked (hub extension link). Today they are prompt commands: Markdown your
agent follows. A read command may be run by an agent any time; a write command only in a turn its owner started. Somebody
else's command is never listed or run for you.

  hub command list
  hub command run acme-standup/standup --arg since=monday --thread msg_…`,
	}
	cmd.AddCommand(newCommandListCmd(opts, stdout), newCommandRunCmd(opts, stdout))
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
			_, _ = fmt.Fprintln(tw, "COMMAND\tKIND\tEFFECTS\tARGUMENTS\tTITLE")
			for _, c := range cmds {
				_, _ = fmt.Fprintf(tw, "%s/%s\t%s\t%s\t%s\t%s\n", c.ExtensionId, c.Id, c.Kind, c.Effects, describeArgs(c.Args), c.Title)
			}
			return tw.Flush()
		},
	}
}

// describeArgs is `since:choice(yesterday|monday)=yesterday channel:string*`: a * marks a required argument.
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

// resolveCommand finds "<extension>/<command>", or a bare command id when only one extension has it.
func resolveCommand(cmds []client.Command, ref string) (client.Command, error) {
	var matches []client.Command
	for _, c := range cmds {
		if ref == c.ExtensionId+"/"+c.Id || (!strings.Contains(ref, "/") && ref == c.Id) {
			matches = append(matches, c)
		}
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
	var key, thread string
	var argPairs []string
	cmd := &cobra.Command{
		Use:   "run <extension>/<command> [--arg name=value]… [--thread msg_…]",
		Short: "Run a command: queue an invocation for your agent (the hub wakes nobody and runs nothing)",
		Long: `Records an invocation of a command for your own agent (with your person token) or for yourself (with an agent token),
in the thread --thread names (any message id of it), after checking the arguments against the command's argument form.
A bare command id works when only one of your extensions has it.

An agent may run a read command any time. A write command works only in a turn its owner started: a session someone else's words
started is refused (exit code 5, forbidden), and so is a command outside the session's own thread. The invocation is queued: the daemon on your
agent's runner takes it, reads the prompt from the folder you linked on that machine, and runs one turn in the thread that posts
the answer there (hub daemon). With no daemon running it waits; with no thread it is refused by the daemon in this version.`,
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
			if inv.ThreadId != nil {
				where = "thread " + *inv.ThreadId
			}
			_, err = fmt.Fprintf(stdout, "Queued %s (%s/%s) for %s in %s\n", inv.Id, inv.ExtensionId, inv.CommandId, inv.Agent.DisplayName, where)
			return err
		},
	}
	cmd.Flags().StringArrayVar(&argPairs, "arg", nil, "an argument, name=value (repeat for more)")
	cmd.Flags().StringVar(&thread, "thread", "", "the thread to run in: any message id (msg_…) of it")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// argFlags names a refused argument as the flag that sets it (#680): the hub's field `/args/<id>` (a JSON pointer) prints as
// `--arg <id>`. Other fields are left as they are.
func argFlags(p *client.Problem) *client.Problem {
	if p == nil || p.Errors == nil {
		return p
	}
	out := *p
	errs := make([]client.FieldError, len(*p.Errors))
	for i, e := range *p.Errors {
		if id, ok := strings.CutPrefix(e.Field, "/args/"); ok && id != "" {
			e.Field = "--arg " + strings.NewReplacer("~1", "/", "~0", "~").Replace(id)
		}
		errs[i] = e
	}
	out.Errors = &errs
	return &out
}
