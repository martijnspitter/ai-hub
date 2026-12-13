package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

// Watching a session live (#706): the owner's "Watch live" in the web asks this runner to open a terminal view of one of
// its sessions. A Viewer is a program on this machine that can show it; today that is Rex. The daemon runs it as a program
// (an argv, never a shell string), finds it on its own, at its start and with every inventory report, and needs no
// setting, no flag and nothing installed for the hub's sake: without Rex it reports no viewer, the hub refuses the
// request and the web offers "Copy terminal command" as before. The view runs `hub session tail <ses> --follow`: it
// reads the transcript on this machine (it never leaves it, ADR-0006, ADR-0013) and sends nothing to the harness.

// View is what a viewer is asked to open: one session, with a label for its tab.
type View struct {
	SessionID string // ses_…, already checked against its format
	Label     string // the thread's title, through termsafe and capped
}

// ViewOutcome is what opening a view came to.
type ViewOutcome struct {
	// Focused is whether the viewer's app was brought to the new tab; false: it is open, but the person has to go there.
	Focused bool
	// Notice is what to tell the owner: "Opened in Rex: AI Hub".
	Notice string
}

// Viewer opens a live view of a session in a terminal on this machine.
type Viewer interface {
	// Name is what the daemon reports in its inventory (can_open_views): "rex".
	Name() string
	// Open opens the view. An error is logged and reported to the owner as a failed request; it never stops the daemon.
	Open(ctx context.Context, v View) (ViewOutcome, error)
}

// ViewerRex is the name of the Rex viewer.
const ViewerRex = "rex"

// rexSession is the Rex session the views go to: created once, then reused.
const rexSession = "AI Hub"

// rexCallTimeout is how long one call to rex may take at most.
const rexCallTimeout = 10 * time.Second

// viewLabelMax caps a tab's label, in characters.
const viewLabelMax = 60

// rexOutputCap bounds what is read from one rex call.
const rexOutputCap = 1 << 20

// rexRun runs a program with an argv and returns its standard output. Replaceable in tests; never a shell.
type rexRun func(ctx context.Context, name string, args ...string) ([]byte, error)

// RexDetector finds Rex on this machine: its CLI on the PATH or inside Rex.app, which must answer `rex whoami`. The fields
// are replaceable for tests; their zero values are the machine's.
type RexDetector struct {
	LookPath   func(file string) (string, error) // default exec.LookPath
	Candidates []string                          // where else a rex CLI lives (default: Rex.app's folders on macOS)
	Run        rexRun                            // default: exec
	HubPath    func() (string, error)            // the hub binary the view runs (default: this one, os.Executable)
}

// Detect returns the viewers it found: none when Rex isn't installed, isn't running, or `rex whoami` doesn't answer.
// Looking never starts Rex (--autostart=false) and never changes it: only `whoami` runs.
func (r RexDetector) Detect(ctx context.Context) []Viewer {
	run := r.Run
	if run == nil {
		run = runProgram
	}
	for _, path := range r.paths() {
		cctx, cancel := context.WithTimeout(ctx, rexCallTimeout)
		_, err := run(cctx, path, "--autostart=false", "--timeout=5s", "whoami")
		cancel()
		if err != nil {
			continue
		}
		return []Viewer{&rexViewer{rex: path, run: run, hub: r.HubPath}}
	}
	return nil
}

// paths are the rex CLIs worth asking, in order, without duplicates: the PATH's first.
func (r RexDetector) paths() []string {
	look := r.LookPath
	if look == nil {
		look = exec.LookPath
	}
	cands := r.Candidates
	if cands == nil {
		cands = rexCandidates()
	}
	var out []string
	if p, err := look("rex"); err == nil && p != "" {
		out = append(out, p)
	}
	for _, c := range cands {
		if info, err := os.Stat(c); err == nil && !info.IsDir() && !containsString(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// rexCandidates are the places the rex CLI lives inside Rex.app and Rex's own folder, for when it isn't on the PATH.
func rexCandidates() []string {
	if runtime.GOOS != "darwin" {
		return nil
	}
	home, _ := os.UserHomeDir()
	apps := []string{"/Applications"}
	if home != "" {
		apps = append(apps, filepath.Join(home, "Applications"))
	}
	var out []string
	for _, dir := range apps {
		out = append(out, filepath.Join(dir, "Rex.app", "Contents", "Helpers", "Rex Server.rex", "Contents", "MacOS", "rex"))
	}
	if home != "" {
		out = append(out, filepath.Join(home, "Library", "Application Support", "com.superlogical.rex", "RexServer", "Versions", "Current", "Rex Server.app", "Contents", "MacOS", "rex"))
	}
	return out
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// runProgram runs name with args (an argv: no shell, no standard input) and returns its standard output, at most
// rexOutputCap bytes. A failing program is an error carrying only its exit status, never its output.
func runProgram(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var out cappedBuffer
	cmd.Stdout = &out
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("%s exited with status %d", filepath.Base(name), exit.ExitCode())
		}
		return nil, fmt.Errorf("couldn't run %s", filepath.Base(name))
	}
	return out.Bytes(), nil
}

// cappedBuffer keeps the first rexOutputCap bytes written and drops the rest.
type cappedBuffer struct{ b bytes.Buffer }

func (c *cappedBuffer) Write(p []byte) (int, error) {
	if room := rexOutputCap - c.b.Len(); room > 0 {
		c.b.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (c *cappedBuffer) Bytes() []byte { return c.b.Bytes() }

// rexViewer opens views in Rex: a tab in the Rex session "AI Hub" (created once, reused), labelled with the thread's title.
type rexViewer struct {
	rex string
	run rexRun
	hub func() (string, error)

	mu sync.Mutex // one view at a time: "AI Hub" is created once
}

// Name implements Viewer.
func (*rexViewer) Name() string { return ViewerRex }

// rexID is what Rex calls a session or a client: a short token of letters, digits and : _ . -. It goes into an argv as
// the value of an option, so it never reads as one.
var rexID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:_.-]{0,127}$`)

// Open implements Viewer: `rex new 'AI Hub'` once, `rex run -s … --label … -- hub session tail <ses> --follow`, then, when
// a Rex app is connected and lets itself be remote controlled, `rex -C … do session.select`.
func (v *rexViewer) Open(ctx context.Context, view View) (ViewOutcome, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	hub, err := v.hubPath()
	if err != nil {
		return ViewOutcome{}, err
	}
	sessionID, err := v.session(ctx)
	if err != nil {
		return ViewOutcome{}, err
	}
	// --shell=none starts the command itself: the argv is not read by a shell. --flag=value forms keep a value from
	// reading as an option.
	if _, err := v.call(ctx, "run", "--session="+sessionID, "--label="+view.Label, "--shell=none", "--", hub, "session", "tail", view.SessionID, "--follow"); err != nil {
		return ViewOutcome{}, fmt.Errorf("rex run: %w", err)
	}
	out := ViewOutcome{Notice: "Opened in Rex: " + rexSession}
	if client := v.appClient(ctx); client != "" {
		if _, err := v.call(ctx, "--client="+client, "do", "session.select", "session_id="+sessionID); err == nil {
			out.Focused = true
		}
	}
	return out, nil
}

func (v *rexViewer) hubPath() (string, error) {
	get := v.hub
	if get == nil {
		get = os.Executable
	}
	path, err := get()
	if err != nil || path == "" {
		return "", errors.New("can't tell which hub binary to run in the view")
	}
	return path, nil
}

// call runs one rex command against the running Rex: never starting it.
func (v *rexViewer) call(ctx context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, rexCallTimeout)
	defer cancel()
	return v.run(ctx, v.rex, append([]string{"--autostart=false", "--timeout=5s"}, args...)...)
}

// session is the id of the Rex session "AI Hub": the one that exists, else a new one.
func (v *rexViewer) session(ctx context.Context) (string, error) {
	id, err := v.findSession(ctx)
	if err != nil || id != "" {
		return id, err
	}
	out, err := v.call(ctx, "new", "--json", rexSession)
	if err != nil {
		return "", fmt.Errorf("rex new: %w", err)
	}
	if id := createdSessionID(out); id != "" {
		return id, nil
	}
	if id, err = v.findSession(ctx); err != nil || id == "" {
		return "", fmt.Errorf("rex made no session %q I can find", rexSession)
	}
	return id, nil
}

// findSession is the id of the Rex session labelled "AI Hub", "" for none.
func (v *rexViewer) findSession(ctx context.Context) (string, error) {
	out, err := v.call(ctx, "ls", "--json")
	if err != nil {
		return "", fmt.Errorf("rex ls: %w", err)
	}
	var list struct {
		Sessions []struct {
			SessionID string `json:"session_id"`
			Label     string `json:"label"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return "", errors.New("rex ls answered something unexpected")
	}
	for _, s := range list.Sessions {
		if s.Label == rexSession && rexID.MatchString(s.SessionID) {
			return s.SessionID, nil
		}
	}
	return "", nil
}

// createdSessionID reads the id `rex new --json` printed: a session_id at the top or under "session"; "" when it isn't there.
func createdSessionID(out []byte) string {
	var created struct {
		SessionID string `json:"session_id"`
		Session   struct {
			SessionID string `json:"session_id"`
		} `json:"session"`
	}
	if json.Unmarshal(out, &created) != nil {
		return ""
	}
	for _, id := range []string{created.SessionID, created.Session.SessionID} {
		if rexID.MatchString(id) {
			return id
		}
	}
	return ""
}

// appClient is the id of a connected Rex app, "" when none: the one to bring to the new tab. A Rex that doesn't allow
// remote control, or has no app open, is no failure: the tab is open all the same.
func (v *rexViewer) appClient(ctx context.Context) string {
	out, err := v.call(ctx, "client", "ls", "--json")
	if err != nil {
		return ""
	}
	var list struct {
		Clients []struct {
			ClientID string `json:"client_id"`
			Info     struct {
				Kind string `json:"kind"`
			} `json:"info"`
			State string `json:"connection_state"`
		} `json:"clients"`
	}
	if json.Unmarshal(out, &list) != nil {
		return ""
	}
	for _, c := range list.Clients {
		if c.Info.Kind == "app" && (c.State == "" || c.State == "connected") && rexID.MatchString(c.ClientID) {
			return c.ClientID
		}
	}
	return ""
}

// viewLabel is the tab's label: the first line of the thread's root message, made safe for a terminal and capped.
func viewLabel(title, sessionID string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(title), "\n")
	line = strings.Join(strings.Fields(termsafe.Sanitize(line)), " ")
	if r := []rune(line); len(r) > viewLabelMax {
		line = string(r[:viewLabelMax-1]) + "…"
	}
	if line == "" {
		line = sessionID
	}
	return line
}
