package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Rex viewer (#706), against a fake `rex` script that logs its argv: the tests never run a real Rex, and never change one.

// fakeRex writes a `rex` that logs every call (arguments separated by U+001F, one call per line) and answers like Rex does.
// Files in its folder switch behaviours: no-whoami (whoami fails), no-app (no Rex app is connected), no-remote (`rex do` is
// refused), no-run (`rex run` fails). It returns the script's path and a function that reads the calls.
func fakeRex(t *testing.T) (path string, calls func() [][]string, switches func(names ...string)) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	script := `#!/bin/sh
dir="` + dir + `"
printf '%s\037' "$@" >> "$dir/calls.log"; echo >> "$dir/calls.log"
cmd=""
for a in "$@"; do
  case "$a" in
    --*) ;;
    *) cmd="$a"; break ;;
  esac
done
case "$cmd" in
  whoami) [ -e "$dir/no-whoami" ] && exit 1; echo "you: uid 501"; exit 0 ;;
  ls) if [ -e "$dir/created" ]; then echo '{"sessions":[{"session_id":"session:other","label":"Work"},{"session_id":"session:aihub","label":"AI Hub"}]}'; else echo '{"sessions":[{"session_id":"session:other","label":"Work"}]}'; fi ;;
  new) touch "$dir/created"; echo '{"session_id":"session:aihub"}' ;;
  run) [ -e "$dir/no-run" ] && { echo "boom /Users/anna/secret" >&2; exit 3; }; exit 0 ;;
  client) if [ -e "$dir/no-app" ]; then echo '{"clients":[{"client_id":"client:cli","info":{"kind":"cli"},"connection_state":"connected"}]}'; else echo '{"clients":[{"client_id":"client:cli","info":{"kind":"cli"},"connection_state":"connected"},{"client_id":"client:app","info":{"kind":"app"},"connection_state":"connected"}]}'; fi ;;
  do) [ -e "$dir/no-remote" ] && exit 1; exit 0 ;;
  *) exit 64 ;;
esac
`
	path = filepath.Join(dir, "rex")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	calls = func() [][]string {
		raw, _ := os.ReadFile(log)
		var out [][]string
		for _, line := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
			if line != "" {
				out = append(out, strings.Split(strings.TrimSuffix(line, "\x1f"), "\x1f"))
			}
		}
		return out
	}
	switches = func(names ...string) {
		for _, n := range names {
			if err := os.WriteFile(filepath.Join(dir, n), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return path, calls, switches
}

func lookPathTo(path string) func(string) (string, error) {
	return func(string) (string, error) { return path, nil }
}

func notFound(string) (string, error) { return "", errors.New("not found") }

// Rex is found on the PATH, or inside Rex.app, when `rex whoami` answers; not found, or `whoami` failing, is no viewer.
func TestRexIsDetectedWhenWhoamiAnswers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	rex, calls, off := fakeRex(t)

	found := RexDetector{LookPath: lookPathTo(rex), Candidates: []string{}}.Detect(ctx)
	if len(found) != 1 || found[0].Name() != "rex" {
		t.Fatalf("with rex on the PATH: %v", found)
	}
	// Looking changes nothing: one whoami, which never starts a missing Rex.
	got := calls()
	if len(got) != 1 || got[0][len(got[0])-1] != "whoami" || !contains(got[0], "--autostart=false") {
		t.Fatalf("detection ran %v", got)
	}

	// Not on the PATH, but inside Rex.app.
	if found := (RexDetector{LookPath: notFound, Candidates: []string{rex}}).Detect(ctx); len(found) != 1 {
		t.Fatalf("with rex in an app folder: %v", found)
	}
	// Nowhere.
	if found := (RexDetector{LookPath: notFound, Candidates: []string{filepath.Join(t.TempDir(), "no-rex")}}).Detect(ctx); len(found) != 0 {
		t.Fatalf("without rex: %v", found)
	}
	// There, but not answering (not running).
	off("no-whoami")
	if found := (RexDetector{LookPath: lookPathTo(rex), Candidates: []string{}}).Detect(ctx); len(found) != 0 {
		t.Fatalf("with a rex that doesn't answer whoami: %v", found)
	}
	// A rex on the PATH that doesn't answer is skipped for the one inside the app that does.
	other, _, _ := fakeRex(t)
	if found := (RexDetector{LookPath: lookPathTo(rex), Candidates: []string{other}}).Detect(ctx); len(found) != 1 {
		t.Fatalf("with a second rex: %v", found)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func openIn(t *testing.T, v Viewer, session, label string) (ViewOutcome, error) {
	t.Helper()
	return v.Open(context.Background(), View{SessionID: session, Label: label})
}

// The first view creates the Rex session "AI Hub", the next ones reuse it; each is one `rex run` of `hub session tail <ses>
// --follow` with a label, an argv: the label, the id and the hub's path are single arguments, never read by a shell.
func TestRexOpensATabInTheAIHubSessionCreatedOnce(t *testing.T) {
	t.Parallel()
	rex, calls, _ := fakeRex(t)
	hub := "/Users/anna/bin/my hub"
	v := RexDetector{LookPath: lookPathTo(rex), Candidates: []string{}, HubPath: func() (string, error) { return hub, nil }}.Detect(context.Background())[0]

	label := `a title; with 'quotes' $(and) "more" --label=x`
	out, err := openIn(t, v, goodSession, label)
	if err != nil || !out.Focused || out.Notice != "Opened in Rex: AI Hub" {
		t.Fatalf("first view: %+v %v", out, err)
	}
	if _, err := openIn(t, v, goodSession, "again"); err != nil {
		t.Fatal(err)
	}

	var news, runs, selects int
	for _, c := range calls() {
		switch {
		case contains(c, "new"):
			news++
			if c[len(c)-1] != rexSession {
				t.Errorf("rex new: %v", c)
			}
		case contains(c, "run"):
			runs++
		case contains(c, "do"):
			selects++
		}
	}
	if news != 1 || runs != 2 || selects != 2 {
		t.Fatalf("new %d, run %d, select %d: %v", news, runs, selects, calls())
	}
	var first []string
	for _, c := range calls() {
		if contains(c, "run") {
			first = c
			break
		}
	}
	want := []string{"--session=session:aihub", "--label=" + label, "--shell=none", "--", hub, "session", "tail", goodSession, "--follow"}
	if i := indexOf(first, "run"); i < 0 || strings.Join(first[i+1:], "|") != strings.Join(want, "|") {
		t.Fatalf("rex run argv: %q, want …%q", first, want)
	}
	// Bringing the app forward is the session select of the connected app, by id.
	for _, c := range calls() {
		if contains(c, "do") {
			if strings.Join(c[len(c)-4:], "|") != "--client=client:app|do|session.select|session_id=session:aihub" {
				t.Fatalf("session select: %q", c)
			}
		}
	}
	// Nothing was ever run but rex's own subcommands, and none of them sends input to a terminal.
	for _, c := range calls() {
		for _, banned := range []string{"send", "send-key", "kill", "write"} {
			if contains(c, banned) {
				t.Errorf("rex %s was called: %v", banned, c)
			}
		}
	}
}

// Without a Rex app to bring forward, or one that doesn't allow remote control, the tab is open all the same.
func TestRexTabIsOpenEvenWhenTheAppCantBeBroughtForward(t *testing.T) {
	t.Parallel()
	for _, off := range []string{"no-app", "no-remote"} {
		rex, _, switches := fakeRex(t)
		switches(off)
		v := RexDetector{LookPath: lookPathTo(rex), Candidates: []string{}, HubPath: func() (string, error) { return "/bin/hub", nil }}.Detect(context.Background())[0]
		out, err := openIn(t, v, goodSession, "x")
		if err != nil || out.Focused || out.Notice != "Opened in Rex: AI Hub" {
			t.Errorf("%s: %+v %v", off, out, err)
		}
	}
}

// A failing `rex run` is an error that says nothing of what rex printed; the next view tries again.
func TestAFailingRexIsAnErrorWithoutItsOutput(t *testing.T) {
	t.Parallel()
	rex, _, switches := fakeRex(t)
	v := RexDetector{LookPath: lookPathTo(rex), Candidates: []string{}, HubPath: func() (string, error) { return "/bin/hub", nil }}.Detect(context.Background())[0]
	switches("no-run")
	_, err := openIn(t, v, goodSession, "x")
	if err == nil || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "/Users") {
		t.Fatalf("error: %v", err)
	}
	if _, err := (&rexViewer{rex: rex, run: runProgram, hub: func() (string, error) { return "", errors.New("no hub") }}).Open(context.Background(), View{SessionID: goodSession, Label: "x"}); err == nil {
		t.Fatal("a view without a hub binary to run")
	}
}

func indexOf(list []string, s string) int {
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
}
