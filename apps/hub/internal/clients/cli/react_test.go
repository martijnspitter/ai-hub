package cli

import (
	"strings"
	"testing"
)

func TestReactAddsAndRemovesAReaction(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	_, out, _ := run(t, "post", "dev", "Can someone look at the flaky test?")
	thread := threadID.FindString(out)

	// The emoji, a word for it, twice (idempotent).
	if code, out, errOut := run(t, "react", thread, "👀"); code != ExitOK || !strings.Contains(out, "Reacted to "+thread+" 👀") || !strings.Contains(out, "👀 1 (Anna)") {
		t.Fatalf("react: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "react", thread, "eyes"); code != ExitOK || !strings.Contains(out, "👀 1 (Anna)") {
		t.Fatalf("react again by name: %d %q", code, out)
	}
	run(t, "react", thread, "done")
	if _, out, _ := run(t, "read", thread); !strings.Contains(out, "👀 1 (Anna) · ✅ 1 (Anna)") {
		t.Fatalf("read shows reactions: %q", out)
	}
	if code, out, _ := run(t, "--json", "react", thread, "👀", "--remove"); code != ExitOK || !strings.Contains(out, `"✅"`) || strings.Contains(out, `"👀"`) {
		t.Fatalf("react --remove --json: %d %q", code, out)
	}
	if code, out, _ := run(t, "react", thread, "👀", "--remove"); code != ExitOK || !strings.Contains(out, "Took your reaction back") {
		t.Fatalf("react --remove: %d %q", code, out)
	}
	// An emoji outside the set is refused, with a hint.
	if code, _, errOut := run(t, "react", thread, "😀"); code == ExitOK || !strings.Contains(errOut, "reaction_not_allowed") && !strings.Contains(errOut, "one of") {
		t.Fatalf("react with 😀: %d %q", code, errOut)
	}
}
