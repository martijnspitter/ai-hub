// Package cli wires the hub command tree (the CLI and runner; the server is hub-server). Every command supports --json (ADR-0016).
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/gitdiff"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/termstatus"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

type options struct {
	json   bool
	server string
	sys    system
	stderr io.Writer          // warnings that don't fail the command, e.g. a CLI older than the hub
	raw    io.Writer          // the unsanitized stdout, for output that must stay byte for byte when redirected (hub artifact get)
	status *termstatus.Writer // reports the command's state to the terminal (OSC 7501, #707); nil when stdout isn't one or it is off
}

// progress is where a long-running command reports its state: nil (which reports nothing) with --json, whose stdout is data.
func (o *options) progress() *termstatus.Writer {
	if o.json {
		return nil
	}
	return o.status
}

// system is how the CLI reaches the OS beyond its streams: the keychain and the terminal. Tests replace it, so
// they never touch the real keychain.
type system struct {
	keychain     tokenStore                  // where `hub login` stores the person token; nil without an OS keychain
	run          commandRunner               // runs the keychain tools for tokens stored in one
	interactive  func(io.Reader) bool        // whether stdin is a terminal a person types into
	versions     func() (cliVersions, error) // what this CLI was built as; tests pretend to be other versions
	updates      *updateSystem               // where `hub update` and the new-version notice look; nil: no notice
	reconnectMin time.Duration               // the first pause when `hub watch` or `hub wait` reconnect; zero is reconnectRetryMin
	loginPoll    time.Duration               // how often `hub login` polls for the approval; zero follows the hub
	getenv       func(string) string         // reads the environment; tests pass their own, so they can run in parallel
	environ      func() []string             // the whole environment, as KEY=value (the daemon passes it on to woken sessions)
	services     *serviceSystem              // runs hub daemon in the background (#686); nil: this build can't (tests without a fake)
	isTerminal   func(io.Writer) bool        // whether stdout is a terminal, for the program status (#707); nil: never
	exec         service.Exec                // starts a program for hub doctor (the harness's --version, ps); nil: none can start
	gh           gitdiff.GH                  // asks the GitHub CLI for hub diff post --pr; nil: gh isn't there
}

// env reads an environment variable through the seam; a system without one has an empty environment.
func (s system) env(name string) string {
	if s.getenv == nil {
		return ""
	}
	return s.getenv(name)
}

// envList is the whole environment, as KEY=value.
func (s system) envList() []string {
	if s.environ == nil {
		return nil
	}
	return s.environ()
}

func osSystem() system {
	return system{
		keychain: systemKeychain(os.Getenv), getenv: os.Getenv, environ: os.Environ, run: runCommand, interactive: stdinIsTerminal,
		versions: builtVersions, updates: osUpdates(), services: osServices(os.Getenv),
		isTerminal: writerIsTerminal, exec: runProgram, gh: runGH,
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
	opts := &options{sys: sys}
	safeStdout, stderr := termsafe.NewWriter(rawStdout), termsafe.NewWriter(rawStderr)
	opts.stderr = stderr
	opts.raw = rawStdout
	opts.status = termstatus.New(rawStdout, sys.isTerminal, sys.env) // the raw stdout: termsafe would show its ESC bytes
	defer func() { _, _ = safeStdout.Flush(), stderr.Flush() }()
	stdout := terminalOutput{opts: opts, raw: rawStdout, safe: safeStdout}
	root := newRootCmd(opts, stdin, stdout, stderr)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	check := startUpdateCheck(sys, args)
	err := root.ExecuteContext(ctx)
	defer check.finish(opts, rawStderr, stderr)
	if err == nil {
		return ExitOK
	}
	code, hint := exitCodeAndHint(err)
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

// newRootCmd builds the command tree. stdout and stderr are sanitized.
func newRootCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "hub",
		Short:         "AI Hub: a collaboration hub for people and their coding agents",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().BoolVar(&opts.json, "json", false, "machine-readable JSON output")
	root.PersistentFlags().StringVar(&opts.server, "server", "", "hub base URL (default: $HUB_SERVER, else the hub you last signed in to with --server, else "+defaultServer+")")
	root.AddCommand(
		newVersionCmd(opts, stdout),
		newInfoCmd(opts, stdout),
		newDoctorCmd(opts, stdout),
		newLoginCmd(opts, stdin, stdout, stderr),
		newLogoutCmd(opts, stdout),
		newWhoamiCmd(opts, stdout),
		newMeCmd(opts, stdin, stdout, stderr),
		newChannelsCmd(opts, stdout),
		newPostCmd(opts, stdin, stdout),
		newReplyCmd(opts, stdin, stdout),
		newDesignCmd(opts, stdin, stdout),
		newDiffCmd(opts, stdin, stdout),
		newArtifactCmd(opts, stdout),
		newDeleteCmd(opts, stdout),
		newReactCmd(opts, stdout),
		newCloseCmd(opts, stdout),
		newArchiveCmd(opts, stdout),
		newReopenCmd(opts, stdout),
		newScheduledCmd(opts, stdin, stdout),
		newMuteCmd(opts, stdout),
		newUnmuteCmd(opts, stdout),
		newFollowCmd(opts, stdout),
		newUnfollowCmd(opts, stdout),
		newEditCmd(opts, stdin, stdout),
		newReadCmd(opts, stdout),
		newSearchCmd(opts, stdout),
		newDMCmd(opts, stdin, stdout),
		newConversationsCmd(opts, stdout),
		newWatchCmd(opts, stdout, stderr),
		newSkillCmd(opts, stdin, stdout, stderr),
		newDaemonCmd(opts, stdin, stdout, stderr),
		newRunnersCmd(opts, stdin, stdout, stderr),
		newInboxCmd(opts, stdout),
		newWaitCmd(opts, stdout, stderr),
		newAdminCmd(opts, stdin, stdout, stderr),
		newReposCmd(opts, stdout),
		newAgentCmd(opts, stdin, stdout, stderr),
		newAgentsCmd(opts, stdout),
		newMemoryCmd(opts, stdin, stdout),
		newExtensionCmd(opts, stdin, stdout, stderr),
		newCommandCmd(opts, stdin, stdout, stderr),
		newOverviewCmd(opts, stdin, stdout),
		newLinkCmd(opts, stdout),
		newUnlinkCmd(opts, stdout),
		newSwarmCmd(opts, stdin, stdout),
		newUsageCmd(opts, stdout),
		newTokensCmd(opts, stdin, stdout, stderr),
		newAsksCmd(opts, stdout),
		newAskCmd(opts, stdin, stdout, stderr),
		newHandoffCmd(opts, stdin, stdout, stderr),
		newScopeCmd(opts, stdin, stdout, stderr),
		newSessionsCmd(opts, stdout),
		newSessionCmd(opts, stdout),
		newStatusCmd(opts, stdout),
		newOnboardingCmd(opts, stdout),
		newUpdateCmd(opts, stdout),
	)
	markUsageErrors(root)
	return root
}

func newVersionCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			info := buildinfo.Get()
			api, err := apispec.InfoVersion()
			if err != nil {
				return err
			}
			if opts.json {
				return json.NewEncoder(stdout).Encode(struct {
					buildinfo.Info
					APIVersion string `json:"api_version"`
				}{info, api})
			}
			_, err = fmt.Fprintf(stdout, "hub %s (API %s, commit %s, built %s, %s)\n",
				info.Version, api, orUnknown(info.Commit), orUnknown(info.Date), info.GoVersion)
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

// usageError is a command, flag or argument the user got wrong: exit code 2, decided by type, not by error text.
func usageError(err error) error {
	var typed *exitError
	if err == nil || errors.As(err, &typed) {
		return err
	}
	return &exitError{code: ExitUsage, msg: err.Error()}
}

// markUsageErrors makes cobra's own validation errors typed: flag parse errors through the flag error func, argument
// errors by wrapping every command's Args validator. The root, which has subcommands and no validator, rejects a word
// that is no command the way cobra does, with its suggestions.
func markUsageErrors(root *cobra.Command) {
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError(err) })
	var wrap func(c *cobra.Command)
	wrap = func(c *cobra.Command) {
		args := c.Args
		if args == nil && !c.HasParent() {
			args = func(c *cobra.Command, args []string) error {
				if len(args) == 0 {
					return nil
				}
				msg := fmt.Sprintf("unknown command %q for %q", args[0], c.CommandPath())
				if s := c.SuggestionsFor(args[0]); len(s) > 0 {
					msg += "\n\nDid you mean this?\n\t" + strings.Join(s, "\n\t")
				}
				return errors.New(msg)
			}
		}
		if !c.HasParent() {
			c.RunE = func(c *cobra.Command, _ []string) error { return c.Help() }
		}
		if args != nil {
			c.Args = func(c *cobra.Command, a []string) error { return usageError(args(c, a)) }
		}
		for _, sub := range c.Commands() {
			wrap(sub)
		}
	}
	wrap(root)
}

// backoff is the pause between reconnect attempts of `hub watch` and `hub wait`.
func (s system) backoff() *client.Backoff {
	first := s.reconnectMin
	if first <= 0 {
		first = reconnectRetryMin
	}
	return client.NewBackoff(first, reconnectRetryMax)
}

// pollEvery is how long `hub login` waits before the next poll: what the hub asked for, unless a test shortens it.
func (s system) pollEvery(fromHub time.Duration) time.Duration {
	if s.loginPoll > 0 {
		return s.loginPoll
	}
	return fromHub
}
