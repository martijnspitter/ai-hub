package gitdiff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// Code says what kind of failure an Error is, so the CLI can pick its exit code.
type Code int

const (
	// Usage: the request can't be met as given (an unknown commit, a clean tree, a limit): nothing was sent.
	Usage Code = iota + 1
	// NotFound: the thing named doesn't exist (a pull request, a commit).
	NotFound
	// Unavailable: a remote could not be reached.
	Unavailable
	// Config: git itself is missing, or this folder is no repository.
	Config
)

// Error is a failure with the advice that goes with it.
type Error struct {
	Code Code
	Msg  string
	Hint string
}

func (e *Error) Error() string { return e.Msg }

func usage(msg, hint string) *Error { return &Error{Code: Usage, Msg: msg, Hint: hint} }

// git runs the local git program in one folder. Nothing else reaches the repository: the changed files come from git,
// never from walking the disk, so what .gitignore leaves out is never read (ADR-0012).
type git struct {
	dir string
	env []string
}

// gitEnv is env without the variables that point git somewhere else (a hook's GIT_DIR, an index), plus the ones that keep
// its output the same everywhere and stop it asking questions.
func gitEnv(env []string) []string {
	drop := map[string]bool{
		"GIT_DIR": true, "GIT_WORK_TREE": true, "GIT_INDEX_FILE": true, "GIT_OBJECT_DIRECTORY": true,
		"GIT_ALTERNATE_OBJECT_DIRECTORIES": true, "GIT_COMMON_DIR": true, "GIT_PREFIX": true, "GIT_NAMESPACE": true,
		"GIT_EXTERNAL_DIFF": true, "GIT_PAGER": true, "GIT_DIFF_OPTS": true, "LC_ALL": true, "GIT_TERMINAL_PROMPT": true,
	}
	out := make([]string, 0, len(env)+3)
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if !drop[name] {
			out = append(out, kv)
		}
	}
	return append(out, "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_PAGER=cat")
}

// settings are config values that change what git prints; they are pinned so that a user's own settings never change
// the document (a prefix, a color, a relative path); an external diff or text converter is switched off per command.
var settings = []string{
	"core.quotepath=false", "color.ui=never", "diff.noprefix=false", "diff.mnemonicPrefix=false", "diff.relative=false",
	"diff.renames=true",
}

func (g git) command(ctx context.Context, args ...string) *exec.Cmd {
	full := []string{"-C", g.dir}
	for _, s := range settings {
		full = append(full, "-c", s)
	}
	cmd := exec.CommandContext(ctx, "git", append(full, args...)...)
	cmd.Env = gitEnv(g.env)
	return cmd
}

// failure turns a failed run into an Error with git's own message.
func failure(err error, stderr string, args []string) error {
	if errors.Is(err, exec.ErrNotFound) {
		return &Error{Code: Config, Msg: "git is not installed", Hint: "hub diff post runs the git program on this machine: install git and try again"}
	}
	msg := strings.TrimSpace(stderr)
	if strings.Contains(msg, "not a git repository") {
		return &Error{Code: Config, Msg: "this folder is not a git repository", Hint: "run hub diff post inside the repository, or pass --dir <folder>"}
	}
	if msg == "" {
		msg = err.Error()
	}
	return fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
}

// run returns git's stdout, trimmed of its final newline.
func (g git) run(ctx context.Context, args ...string) (string, error) {
	out, err := g.runRaw(ctx, args...)
	return strings.TrimRight(string(out), "\n"), err
}

func (g git) runRaw(ctx context.Context, args ...string) ([]byte, error) {
	cmd := g.command(ctx, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return stdout.Bytes(), failure(err, stderr.String(), args)
	}
	return stdout.Bytes(), nil
}

// stream runs git and hands its stdout to read while it runs, so a big diff is never held whole. An exit code in ok is
// not a failure (git diff --no-index exits 1 when the files differ).
func (g git) stream(ctx context.Context, ok []int, read func(io.Reader) error, args ...string) error {
	cmd := g.command(ctx, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return failure(err, stderr.String(), args)
	}
	readErr := read(out)
	_, _ = io.Copy(io.Discard, out) // let git finish when read stopped early
	waitErr := cmd.Wait()
	if readErr != nil {
		return readErr
	}
	var exit *exec.ExitError
	if errors.As(waitErr, &exit) {
		for _, code := range ok {
			if exit.ExitCode() == code {
				return nil
			}
		}
	}
	if waitErr != nil {
		return failure(waitErr, stderr.String(), args)
	}
	return nil
}
