// Package command wires the hub-server command tree: serve, healthcheck and init (ADR-0031). The hub binary has
// no part in it; the CLI, runner and TUI live in internal/clients and internal/runner.
package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/exitcode"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

const defaultServer = "http://127.0.0.1:8080"

type options struct {
	json             bool
	server           string
	sys              system
	stdoutIsTerminal bool // stdout is a terminal someone reads: hub-server init won't print secrets to it
}

// system is how hub-server init reaches the terminal. Tests replace it.
type system struct {
	interactive      func(io.Reader) bool            // whether stdin is a terminal a person types into
	readSecret       func(io.Reader) (string, error) // reads a line from the terminal without echo; nil in tests
	outputIsTerminal func(io.Writer) bool            // whether stdout is a terminal; nil in tests
}

func osSystem() system {
	return system{interactive: stdinIsTerminal, readSecret: readHiddenLine, outputIsTerminal: stdoutIsTerminal}
}

// stdinIsTerminal reports whether r is a terminal. A character device is not enough: /dev/null is one too.
func stdinIsTerminal(r io.Reader) bool {
	f, ok := r.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(f.Fd())
}

// exitError carries an exit code and a hint for the caller.
type exitError struct {
	code int
	msg  string
	hint string
}

func (e *exitError) Error() string { return e.msg }

// Run executes hub-server and returns the process exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return RunContext(context.Background(), args, stdin, stdout, stderr)
}

// RunContext is Run with a context.
func RunContext(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return runWith(ctx, osSystem(), args, stdin, stdout, stderr)
}

func runWith(ctx context.Context, sys system, args []string, stdin io.Reader, rawStdout, rawStderr io.Writer) int {
	opts := &options{sys: sys, stdoutIsTerminal: sys.outputIsTerminal != nil && sys.outputIsTerminal(rawStdout)}
	safeStdout, stderr := termsafe.NewWriter(rawStdout), termsafe.NewWriter(rawStderr)
	defer func() { _, _ = safeStdout.Flush(), stderr.Flush() }()
	stdout := terminalOutput{opts: opts, raw: rawStdout, safe: safeStdout}
	root := newRootCmd(opts, stdin, stdout, stderr, rawStderr)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	err := root.ExecuteContext(ctx)
	if err == nil {
		return exitcode.OK
	}
	code, hint := exitcode.Error, ""
	var typed *exitError
	if errors.As(err, &typed) {
		code, hint = typed.code, typed.hint
	} else if isUsageError(err) {
		code = exitcode.Usage
	}
	_, _ = fmt.Fprintln(stderr, "error:", err)
	if hint != "" {
		_, _ = fmt.Fprintln(stderr, "hint:", hint)
	}
	return code
}

// terminalOutput is stdout: what hub-server prints for people is sanitized (termsafe, #116); --json output is data and
// passes unchanged (encoding/json escapes control characters).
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

// newRootCmd builds the command tree. stdout and stderr are sanitized; serverLog is the raw stderr for
// `hub-server serve`, whose logs escape what they quote.
func newRootCmd(opts *options, stdin io.Reader, stdout, stderr, serverLog io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "hub-server",
		Short:         "AI Hub server: serves the API and the web app",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().BoolVar(&opts.json, "json", false, "machine-readable JSON output")
	root.PersistentFlags().StringVar(&opts.server, "server", "", "hub base URL for init --check (default $HUB_SERVER or "+defaultServer+")")
	root.AddCommand(
		newServeCmd(serverLog),
		newHealthcheckCmd(),
		newInitCmd(opts, stdin, stdout, stderr),
		newVersionCmd(opts, stdout),
	)
	return root
}

func newVersionCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the release version and the API version",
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
			_, err = fmt.Fprintf(stdout, "hub-server %s (API %s, commit %s, built %s, %s)\n",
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

// serverURL resolves the hub base URL: --server, then $HUB_SERVER, then the local default.
func serverURL(flag string) string {
	if flag != "" {
		return strings.TrimRight(flag, "/")
	}
	if v := os.Getenv("HUB_SERVER"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return defaultServer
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
