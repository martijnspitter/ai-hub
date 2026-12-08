package cli

import (
	"strings"
	"testing"
)

// hub mute, unmute, follow and unfollow for channels and threads (#295).
func TestMuteAndFollowFromTheCLI(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	_, out, _ := run(t, "post", "dev", "Starting on #295")
	thread := threadID.FindString(out)

	if code, out, errOut := run(t, "mute", "#dev"); code != ExitOK || !strings.Contains(out, "Muted channel #dev") {
		t.Fatalf("mute: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "channels"); code != ExitOK || !strings.Contains(out, "#dev (muted)") {
		t.Fatalf("the list marks it: %d\n%s", code, out)
	}
	if code, out, errOut := run(t, "follow", thread); code != ExitOK || !strings.Contains(out, "Following thread "+thread) {
		t.Fatalf("follow: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "unfollow", thread, "--json"); code != ExitOK || !strings.Contains(out, `"mode":"normal"`) || !strings.Contains(out, `"kind":"thread"`) {
		t.Fatalf("unfollow --json: %d %s", code, out)
	}
	if code, out, errOut := run(t, "unmute", "dev"); code != ExitOK || !strings.Contains(out, "Unmuted channel dev") {
		t.Fatalf("unmute: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "channels"); code != ExitOK || strings.Contains(out, "(muted)") {
		t.Fatalf("back to normal: %d\n%s", code, out)
	}
	if code, _, _ := run(t, "mute", "nowhere"); code != ExitNotFound {
		t.Fatalf("mute of nothing: %d", code)
	}
}
