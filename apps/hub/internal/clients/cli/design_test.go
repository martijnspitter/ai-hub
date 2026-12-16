package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

var artifactIDRe = regexp.MustCompile(`art_[0-9a-z]{26}`)

// signedInAgentInThread signs Anna in, makes #dev and a thread in it, and switches to her agent's token.
func signedInAgentInThread(t *testing.T) (thread string) {
	t.Helper()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %s", errOut)
	}
	_, out, _ := run(t, "post", "dev", "Which inbox layout?")
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	return threadID.FindString(out)
}

func writeHTML(t *testing.T, name, html string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(html), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// Two designs and a new version, through hub design post, hub read, hub artifact get and withdraw (#786).
func TestDesignPostReadGetAndWithdraw(t *testing.T) {
	t.Parallel()
	thread := signedInAgentInThread(t)
	// CRLF and an escape byte: hub artifact get must give back what was posted, not what a terminal may show.
	pageA := "<!doctype html>\r\n<title>A</title><p>roomy\x1b[31m</p>\r\n"
	a := writeHTML(t, "a.html", pageA)
	b := writeHTML(t, "b.html", "<!doctype html><title>B</title><p>compact</p>")

	code, out, errOut := run(t, "design", "post", a, b, "--thread", thread,
		"--name", "A · Roomy", "--rationale", "Large rows, one filter bar", "--name", "B · Compact", "--rationale", "Dense table",
		"--message", "Two takes on the inbox")
	ids := slices.Compact(artifactIDRe.FindAllString(out, -1)) // each id is shown with its link
	if code != ExitOK || len(ids) < 2 || !strings.Contains(out, "Posted 2 designs in thread "+thread) || !strings.Contains(out, "A · Roomy") ||
		!strings.Contains(out, "open: "+getenvFor(t)("HUB_SERVER")+"/designs/"+ids[0]) {
		t.Fatalf("design post: %d\n%s%s", code, out, errOut)
	}
	idA, idB := ids[0], ids[1]

	// hub read shows the card's text version and one link per design.
	code, out, errOut = run(t, "read", thread)
	if code != ExitOK || !strings.Contains(out, "Two takes on the inbox") ||
		!strings.Contains(out, "Design 1/2: A · Roomy ("+idA+")\n    Large rows, one filter bar") ||
		!strings.Contains(out, "Design 2/2: B · Compact ("+idB+")") ||
		!strings.Contains(out, "  Open A · Roomy: "+getenvFor(t)("HUB_SERVER")+"/designs/"+idA+"\n") ||
		!strings.Contains(out, "  Open B · Compact: "+getenvFor(t)("HUB_SERVER")+"/designs/"+idB+"\n") {
		t.Fatalf("read: %d\n%s%s", code, out, errOut)
	}

	// The content comes back byte for byte when it is redirected.
	if code, out, errOut := run(t, "artifact", "get", idA); code != ExitOK || out != pageA {
		t.Fatalf("artifact get: %d %q %q", code, out, errOut)
	}

	// A new version of B: --supersedes, and the chain shows it.
	b2 := writeHTML(t, "b2.html", "<!doctype html><title>B2</title><p>compact, tighter</p>")
	code, out, errOut = run(t, "design", "post", b2, "--thread", thread, "--name", "B · Compact", "--supersedes", idB, "--json")
	var posted struct {
		Artifacts []client.Artifact `json:"artifacts"`
		Message   client.Message    `json:"message"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &posted) != nil || len(posted.Artifacts) != 1 || posted.Artifacts[0].Supersedes == nil ||
		*posted.Artifacts[0].Supersedes != idB || posted.Message.Cards == nil || len(*posted.Message.Cards) != 1 {
		t.Fatalf("design post --supersedes --json: %d %q %q", code, out, errOut)
	}
	idB2 := posted.Artifacts[0].Id
	code, out, errOut = run(t, "artifact", "get", idB2, "--json")
	var detail client.ArtifactDetail
	if code != ExitOK || json.Unmarshal([]byte(out), &detail) != nil || detail.Artifact.Id != idB2 ||
		len(detail.Versions) != 2 || detail.Versions[0].Id != idB || detail.Versions[1].Id != idB2 {
		t.Fatalf("artifact get --json: %d %q %q", code, out, errOut)
	}

	// Withdrawn: the content is gone (exit 3) with the hub's hint, and it can't be the base of a version.
	code, out, errOut = run(t, "artifact", "withdraw", idB)
	if code != ExitOK || !strings.Contains(out, "Withdrew "+idB) {
		t.Fatalf("artifact withdraw: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "artifact", "get", idB); code != ExitNotFound || !strings.Contains(errOut, "artifact_withdrawn") || !strings.Contains(errOut, "hint:") {
		t.Fatalf("get a withdrawn one: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "design", "post", b2, "--thread", thread, "--name", "B3", "--supersedes", idB); code != ExitConflict || !strings.Contains(errOut, "supersedes_withdrawn") || !strings.Contains(errOut, b2) {
		t.Fatalf("supersede a withdrawn one: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "artifact", "get", "art_01h455vb4pex5vsknk084sn02q"); code != ExitNotFound || !strings.Contains(errOut, "artifact_not_found") {
		t.Fatalf("get an unknown one: %d %q", code, errOut)
	}
}

// The thread is the one the session was woken for when --thread is left out; the text comes from stdin with -m -.
func TestDesignPostTakesTheThreadFromTheSessionAndTheTextFromStdin(t *testing.T) {
	t.Parallel()
	thread := signedInAgentInThread(t)
	setenv(t, "HUB_TRIGGER", thread)
	a := writeHTML(t, "a.html", "<!doctype html><p>a</p>")

	if code, out, errOut := runIn(t, "Take a look:\n\n- one design", "design", "post", a, "--name", "A", "-m", "-"); code != ExitOK || !strings.Contains(out, "Posted 1 design in thread "+thread) {
		t.Fatalf("design post: %d %q %q", code, out, errOut)
	}
	if _, out, _ := run(t, "read", thread); !strings.Contains(out, "Take a look:") || !strings.Contains(out, "- one design") || !strings.Contains(out, "Design 1/1: A (art_") {
		t.Fatalf("read:\n%s", out)
	}
	// Without a message the reply names the designs.
	if code, _, errOut := run(t, "design", "post", a, a, "--name", "A", "--name", "B"); code != ExitOK {
		t.Fatalf("design post without a message: %d %q", code, errOut)
	}
	if _, out, _ := run(t, "read", thread); !strings.Contains(out, "2 designs: A · B") {
		t.Fatalf("read:\n%s", out)
	}

	setenv(t, "HUB_TRIGGER", "")
	if code, _, errOut := run(t, "design", "post", a, "--name", "A"); code != ExitUsage || !strings.Contains(errOut, "no thread to post in") || !strings.Contains(errOut, "--thread") {
		t.Fatalf("no thread: %d %q", code, errOut)
	}
}

// Every mistake the CLI can see is refused before anything is sent, and names the file.
func TestDesignPostChecksTheFilesBeforeSending(t *testing.T) {
	t.Parallel()
	thread := signedInAgentInThread(t)
	good := writeHTML(t, "good.html", "<!doctype html><p>ok</p>")
	big := writeHTML(t, "big.html", "<!doctype html>"+strings.Repeat("a", 1<<20))
	badUTF8 := writeHTML(t, "bad.html", "<p>\xff\xfe</p>")
	empty := writeHTML(t, "empty.html", "")
	longName := strings.Repeat("n", 81)

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"too big", []string{"design", "post", good, big, "--name", "A", "--name", "B"}, "big.html is 1.0 MB: a design is at most 1 MiB (1048576 bytes)"},
		{"not UTF-8", []string{"design", "post", badUTF8, "--name", "A"}, "bad.html is not UTF-8"},
		{"empty", []string{"design", "post", empty, "--name", "A"}, "empty.html is empty"},
		{"missing file", []string{"design", "post", "nope.html", "--name", "A"}, "nope.html"},
		{"four files", []string{"design", "post", good, good, good, good, "--name", "A", "--name", "B", "--name", "C", "--name", "D"}, "at most 3"},
		{"names missing", []string{"design", "post", good, good, "--name", "A"}, "2 file(s) but 1 --name"},
		{"rationales missing", []string{"design", "post", good, good, "--name", "A", "--name", "B", "--rationale", "x"}, "2 file(s) but 1 --rationale"},
		{"supersedes missing", []string{"design", "post", good, good, "--name", "A", "--name", "B", "--supersedes", "art_x"}, "2 file(s) but 1 --supersedes"},
		{"bad supersedes", []string{"design", "post", good, "--name", "A", "--supersedes", "msg_x"}, "is not a design id"},
		{"long name", []string{"design", "post", good, "--name", longName}, "the name of " + good},
		{"multi-line rationale", []string{"design", "post", good, "--name", "A", "--rationale", "a\nb"}, "the rationale of " + good},
	}
	for _, tc := range cases {
		args := slices.Concat(tc.args, []string{"--thread", thread})
		code, _, errOut := run(t, args...)
		if code != ExitUsage || !strings.Contains(errOut, tc.want) || !strings.Contains(errOut, "hint:") {
			t.Errorf("%s: %d %q, want exit %d and %q", tc.name, code, errOut, ExitUsage, tc.want)
		}
	}
	// Nothing reached the thread.
	if _, out, _ := run(t, "read", thread); strings.Contains(out, "Design ") {
		t.Fatalf("a refused design was posted:\n%s", out)
	}
}

// A file the hub refuses after another was posted: the error names what exists, and the same command with the same
// key finishes the job without posting the first one twice.
func TestDesignPostAfterAPartialFailureCanBeRunAgain(t *testing.T) {
	t.Parallel()
	thread := signedInAgentInThread(t)
	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	a := writeHTML(t, "a.html", "<!doctype html><p>a</p>")
	b := writeHTML(t, "b.html", "<!doctype html>\n<script>var token = \""+secret+"\"</script>")

	code, out, errOut := run(t, "design", "post", a, b, "--thread", thread, "--name", "A", "--name", "B", "--idempotency-key", "try1")
	first := artifactIDRe.FindString(errOut)
	if code != ExitSecretDetected || out != "" || first == "" || !strings.Contains(errOut, "b.html:") || !strings.Contains(errOut, "secret_detected") ||
		!strings.Contains(errOut, "line 2") || strings.Contains(errOut, secret) ||
		!strings.Contains(errOut, "already posted, with no design card yet: "+first) || !strings.Contains(errOut, "--idempotency-key try1") {
		t.Fatalf("partial failure: %d %q %q", code, out, errOut)
	}
	if err := os.WriteFile(b, []byte("<!doctype html><p>b</p>"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = run(t, "design", "post", a, b, "--thread", thread, "--name", "A", "--name", "B", "--idempotency-key", "try1")
	if code != ExitOK || !strings.Contains(out, first) {
		t.Fatalf("run again: %d %q %q", code, out, errOut)
	}
	_, out, _ = run(t, "read", thread)
	if n := strings.Count(out, "Design 1/2: A"); n != 1 || strings.Count(out, first) < 1 || len(artifactIDRe.FindAllString(out, -1)) != 4 { // 2 in the text, 2 in the links
		t.Fatalf("the first design was posted twice, or the card is missing:\n%s", out)
	}
}

// The reply fails (the thread is not one the card can be posted in) after the designs were posted: the error says so.
func TestDesignFailureNamesWhatWasPosted(t *testing.T) {
	t.Parallel()
	err := designFailure(&exitError{code: ExitUsage, msg: "Invalid card (invalid_card)", hint: "use one to three designs"}, "",
		[]client.Artifact{{Id: "art_1", Name: "A"}, {Id: "art_2", Name: "B"}}, "the reply with the design card", "k9")
	var ee *exitError
	if code, hint := exitCodeAndHint(err); code != ExitUsage || !strings.Contains(err.Error(), "the reply with the design card failed: Invalid card") ||
		!strings.Contains(err.Error(), "art_1 (A), art_2 (B)") || !strings.Contains(hint, "use one to three designs") ||
		!strings.Contains(hint, "--idempotency-key k9") || !strings.Contains(hint, "hub artifact withdraw") {
		t.Fatalf("designFailure: %v %v %q", err, ee, hint)
	}
}

func TestArtifactProblemsHaveStableExitCodes(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]int{
		"invalid_artifact": ExitUsage, "artifact_too_large": ExitUsage, "invalid_supersedes": ExitUsage,
		"card_artifact_not_in_thread": ExitUsage, "card_artifact_wrong_kind": ExitUsage,
		"artifact_thread_full": ExitConflict, "supersedes_withdrawn": ExitConflict, "card_artifact_withdrawn": ExitConflict,
		"artifact_withdrawn": ExitNotFound, "artifact_content_missing": ExitNotFound,
		"artifact_not_found": ExitNotFound, "not_artifact_author": ExitForbidden, "secret_detected": ExitSecretDetected,
	} {
		status := 422
		switch code {
		case "artifact_not_found":
			status = 404
		case "not_artifact_author":
			status = 403
		case "artifact_withdrawn", "artifact_content_missing":
			status = 410
		}
		if got := exitCodeFor(&client.Problem{Code: code, Status: status}); got != want {
			t.Errorf("%s: exit %d, want %d", code, got, want)
		}
	}
}

// An artifact's content on a terminal is shown with control characters made visible; redirected it is verbatim (above).
func TestArtifactGetOnATerminalMakesControlCharactersVisible(t *testing.T) {
	t.Parallel()
	thread := signedInAgentInThread(t)
	a := writeHTML(t, "a.html", "<p>hi\x1b[31m</p>")
	_, out, _ := run(t, "design", "post", a, "--thread", thread, "--name", "A")
	id := artifactIDRe.FindString(out)

	var stdout, stderr bytes.Buffer
	sys := testSystem(t, false)
	sys.isTerminal = func(io.Writer) bool { return true }
	code := runWith(context.Background(), sys, []string{"artifact", "get", id}, strings.NewReader(""), &stdout, &stderr)
	if code != ExitOK || stdout.String() != "<p>hi<U+001B>[31m</p>" {
		t.Fatalf("artifact get on a terminal: %d %q %q", code, stdout.String(), stderr.String())
	}
}
