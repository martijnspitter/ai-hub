// Package cli wires the hub command tree. Every command supports --json (ADR-0016).
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/buildinfo"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/termsafe"
)

type options struct {
	json             bool
	server           string
	sys              system
	stdoutIsTerminal bool      // stdout is a terminal someone reads: hub init won't print secrets to it
	stderr           io.Writer // warnings that don't fail the command, e.g. a CLI older than the hub
}

// system is how the CLI reaches the OS beyond its streams: the keychain and the terminal. Tests replace it, so
// they never touch the real keychain.
type system struct {
	keychain         tokenStore                      // where `hub login` stores the person token; nil without an OS keychain
	run              commandRunner                   // runs the keychain tools for tokens stored in one
	interactive      func(io.Reader) bool            // whether stdin is a terminal a person types into
	readSecret       func(io.Reader) (string, error) // reads a line from the terminal without echo (hub init); nil in tests
	outputIsTerminal func(io.Writer) bool            // whether stdout is a terminal; nil in tests
	versions         func() (cliVersions, error)     // what this CLI was built as; tests pretend to be other versions
}

func osSystem() system {
	return system{
		keychain: systemKeychain(), run: runCommand, interactive: stdinIsTerminal,
		readSecret: readHiddenLine, outputIsTerminal: stdoutIsTerminal, versions: builtVersions,
	}
}

// Run executes the CLI and returns the process exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return RunContext(context.Background(), args, stdin, stdout, stderr)
}

// RunContext is Run with a context; cancelling it stops long-running commands such as `hub watch`.
func RunContext(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return runWith(ctx, osSystem(), args, stdin, stdout, stderr)
}

func runWith(ctx context.Context, sys system, args []string, stdin io.Reader, rawStdout, rawStderr io.Writer) int {
	opts := &options{sys: sys, stdoutIsTerminal: sys.outputIsTerminal != nil && sys.outputIsTerminal(rawStdout)}
	safeStdout, stderr := termsafe.NewWriter(rawStdout), termsafe.NewWriter(rawStderr)
	opts.stderr = stderr
	defer func() { _, _ = safeStdout.Flush(), stderr.Flush() }()
	stdout := terminalOutput{opts: opts, raw: rawStdout, safe: safeStdout}
	root := newRootCmd(opts, stdin, stdout, stderr, rawStderr)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	err := root.ExecuteContext(ctx)
	if err == nil {
		return ExitOK
	}
	code, hint := exitCodeAndHint(err)
	var typed *exitError
	if !errors.As(err, &typed) && isUsageError(err) {
		code = ExitUsage
	}
	_, _ = fmt.Fprintln(stderr, "error:", err)
	if hint != "" {
		_, _ = fmt.Fprintln(stderr, "hint:", hint)
	}
	return code
}

// terminalOutput is the CLI's stdout: what it prints for people and agents is sanitized (termsafe, #116), since it
// holds text other people wrote; --json output is data and passes unchanged (encoding/json escapes control characters).
type terminalOutput struct {
	opts *options
	raw  io.Writer
	safe *termsafe.Writer
}

func (o terminalOutput) Write(p []byte) (int, error) {
	if o.opts.json {
		return o.raw.Write(p)
	}
	return o.safe.Write(p)
}

// newRootCmd builds the command tree. stdout and stderr are sanitized; serverLog is the raw stderr for `hub serve`,
// whose logs escape what they quote.
func newRootCmd(opts *options, stdin io.Reader, stdout, stderr, serverLog io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "hub",
		Short:         "AI Hub: a collaboration hub for people and their coding agents",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().BoolVar(&opts.json, "json", false, "machine-readable JSON output")
	root.PersistentFlags().StringVar(&opts.server, "server", "", "hub base URL (default $HUB_SERVER or "+defaultServer+")")
	root.AddCommand(
		newVersionCmd(opts, stdout),
		newInfoCmd(opts, stdout),
		newLoginCmd(opts, stdout, stderr),
		newLogoutCmd(opts, stdout),
		newWhoamiCmd(opts, stdout),
		newChannelsCmd(opts, stdout),
		newPostCmd(opts, stdin, stdout),
		newReplyCmd(opts, stdin, stdout),
		newDeleteCmd(opts, stdout),
		newEditCmd(opts, stdin, stdout),
		newReadCmd(opts, stdout),
		newDMCmd(opts, stdin, stdout),
		newConversationsCmd(opts, stdout),
		newWatchCmd(opts, stdout, stderr),
		newSkillCmd(stdout),
		newServeCmd(serverLog),
		newHealthcheckCmd(),
		newDaemonCmd(opts, stdin, stdout, stderr),
		newRunnersCmd(opts, stdin, stdout, stderr),
		newTUICmd(opts),
		newInboxCmd(opts, stdout),
		newWaitCmd(opts, stdout, stderr),
		newAdminCmd(opts, stdin, stdout, stderr),
		newAgentCmd(opts, stdin, stdout, stderr),
		newAgentsCmd(opts, stdout),
		newMemoryCmd(opts, stdin, stdout),
		newTasksCmd(opts, stdin, stdout),
		newSwarmCmd(opts, stdin, stdout),
		newTokensCmd(opts, stdin, stdout, stderr),
		newAsksCmd(opts, stdout),
		newAskCmd(opts, stdin, stdout, stderr),
		newHandoffCmd(opts, stdin, stdout, stderr),
		newInitCmd(opts, stdin, stdout, stderr),
		newSessionsCmd(opts, stdout),
		newStatusCmd(opts, stdout),
	)
	return root
}

func newVersionCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			info := buildinfo.Get()
			if opts.json {
				return json.NewEncoder(stdout).Encode(info)
			}
			_, err := fmt.Fprintf(stdout, "hub %s (commit %s, built %s, %s)\n",
				info.Version, orUnknown(info.Commit), orUnknown(info.Date), info.GoVersion)
			return err
		},
	}
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}

// isUsageError detects cobra's argument and flag validation errors.
func isUsageError(err error) bool {
	msg := err.Error()
	for _, p := range []string{"unknown command", "unknown flag", "unknown shorthand flag", "accepts ", "requires ", "invalid argument", "flag needs an argument"} {
		if strings.Contains(msg, p) {
			return true
		}
	}
	return false
}
