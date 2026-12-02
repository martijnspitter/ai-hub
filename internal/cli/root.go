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

	"github.com/martijnspitter/ai-hub/internal/platform/buildinfo"
)

type options struct {
	json   bool
	server string
	sys    system
	stderr io.Writer // warnings that don't fail the command, e.g. a CLI older than the hub
}

// system is how the CLI reaches the OS beyond its streams: the keychain and the terminal. Tests replace it, so
// they never touch the real keychain.
type system struct {
	keychain    tokenStore                  // where `hub login` stores the person token; nil without an OS keychain
	run         commandRunner               // runs the keychain tools for tokens stored in one
	interactive func(io.Reader) bool        // whether stdin is a terminal a person types into
	versions    func() (cliVersions, error) // what this CLI was built as; tests pretend to be other versions
}

func osSystem() system {
	return system{keychain: systemKeychain(), run: runCommand, interactive: stdinIsTerminal, versions: builtVersions}
}

// Run executes the CLI and returns the process exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return RunContext(context.Background(), args, stdin, stdout, stderr)
}

// RunContext is Run with a context; cancelling it stops long-running commands such as `hub watch`.
func RunContext(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return runWith(ctx, osSystem(), args, stdin, stdout, stderr)
}

func runWith(ctx context.Context, sys system, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	root := newRootCmd(sys, stdin, stdout, stderr)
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

func newRootCmd(sys system, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	opts := &options{sys: sys, stderr: stderr}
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
		newReadCmd(opts, stdout),
		newDMCmd(opts, stdin, stdout),
		newConversationsCmd(opts, stdout),
		newWatchCmd(opts, stdout, stderr),
		newSkillCmd(stdout),
		newServeCmd(stderr),
		newHealthcheckCmd(),
		newDaemonCmd(),
		newTUICmd(opts),
		newInboxCmd(opts, stdout),
		newWaitCmd(opts, stdout, stderr),
		newAdminCmd(opts, stdin, stdout, stderr),
		newAgentCmd(opts, stdin, stdout, stderr),
		newTokensCmd(opts, stdin, stdout, stderr),
		newAsksCmd(opts, stdout),
		newAskCmd(opts, stdin, stdout, stderr),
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

func newDaemonCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "daemon",
		Short: "Run the runner daemon for your agent",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return notImplemented("hub daemon", "14")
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
