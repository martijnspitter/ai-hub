package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
)

// commandContextEnv is the variable the daemon sets for a command's turn (ADR-0038 decision 4). An agent never reads it itself: a harness
// that allows only `hub …` can't (#819). The hub CLI reads its own environment: `hub command context` prints it, `hub command result`
// takes the invocation from it.
const commandContextEnv = "HUB_COMMAND_CONTEXT_JSON"

// currentCommandContext is the context of the command run this process belongs to. Without one it says what to do instead.
func currentCommandContext(opts *options) (*daemon.CommandContext, error) {
	raw := opts.sys.env(commandContextEnv)
	if strings.TrimSpace(raw) == "" {
		return nil, &exitError{
			code: ExitUsage, msg: "this isn't a command run: " + commandContextEnv + " is not set",
			hint: "a command's agent session has it; elsewhere name the invocation: hub command result cmi_… --from-file -",
		}
	}
	var cc daemon.CommandContext
	if err := json.Unmarshal([]byte(raw), &cc); err != nil {
		return nil, &exitError{code: ExitConfig, msg: commandContextEnv + " is not valid JSON", hint: "the daemon sets it for a command's run; don't change it"}
	}
	return &cc, nil
}

func newCommandContextCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "context",
		Short: "Print what this command run is about (the invocation, thread, invoker, arguments, references)",
		Long: `Prints the context of the command run this session belongs to: the command, its invocation (cmi_…), the thread, who ran it, the
arguments, the item each reference argument names (references.<argument>: repository, number, url, state, CI) and the declared
output. The daemon puts it in HUB_COMMAND_CONTEXT_JSON; read it here, never from the variable (a harness that allows only hub
commands can't). --json prints it as the daemon wrote it. Exit code 2 when this session runs no command.`,
		Example: `  hub command context
  hub command context --json`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			cc, err := currentCommandContext(opts)
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, cc)
			}
			return writeCommandContext(stdout, cc)
		},
	}
}

func writeCommandContext(w io.Writer, cc *daemon.CommandContext) error {
	lines := []string{
		"command: " + cc.Command,
		"invocation: " + cc.Invocation,
		"thread: " + cc.Thread,
		fmt.Sprintf("invoker: %s (@%s, %s)", cc.Invoker.Name, cc.Invoker.Handle, cc.Invoker.Type),
	}
	for _, id := range slices.Sorted(maps.Keys(cc.Arguments)) {
		lines = append(lines, fmt.Sprintf("argument %s: %s", id, cc.Arguments[id]))
	}
	for _, id := range slices.Sorted(maps.Keys(cc.References)) {
		r := cc.References[id]
		lines = append(lines, fmt.Sprintf("reference %s: %s (%s, %s %s)", id, daemon.ReferenceLine(r), r.Url, r.Kind, r.State))
	}
	if out := describeOutput(cc.Output); out != "" {
		lines = append(lines, out)
	}
	_, err := fmt.Fprintln(w, strings.Join(lines, "\n"))
	return err
}
