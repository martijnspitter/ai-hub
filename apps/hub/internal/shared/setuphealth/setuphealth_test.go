package setuphealth

import (
	"strings"
	"testing"
)

const install = "curl -fsSL https://hub.acme.test/install | sh"

func allOK() []SetupCheck {
	return []SetupCheck{{"skill", StatusOK, ""}, {"harness", StatusOK, ""}, {"daemon", StatusOK, ""}}
}

// render writes a verdict as "✓versions ✗skill": the hub's answer in order.
func render(checks []Check) string {
	var out []string
	for _, c := range checks {
		mark := "✗"
		if c.OK {
			mark = "✓"
		}
		out = append(out, mark+c.Key)
	}
	return strings.Join(out, " ")
}

func TestHealthOf(t *testing.T) {
	t.Parallel()
	skillFails := allOK()
	skillFails[0] = SetupCheck{"skill", StatusFail, "hub skill install"}
	skipped := allOK()
	skipped[1] = SetupCheck{"harness", "skipped", ""}
	for _, tc := range []struct {
		name, version, release string
		reported               []SetupCheck
		wantOK                 bool
		want, detail, fix      string // detail and fix of the first failing check
	}{
		{"matching", "0.4.36", "0.4.36", allOK(), true, "✓versions ✓skill ✓harness ✓daemon", "", ""},
		{"a leading v on either side is no difference", "v0.4.36", "0.4.36", allOK(), true, "✓versions ✓skill ✓harness ✓daemon", "", ""},
		{"outdated", "0.4.35", "0.4.36", allOK(), false, "✗versions ✓skill ✓harness ✓daemon", "Your daemon is version 0.4.35 and this hub is 0.4.36.", "hub update --version v0.4.36"},
		{"ahead of the hub is no match either", "0.4.37", "0.4.36", allOK(), false, "✗versions ✓skill ✓harness ✓daemon", "Your daemon is version 0.4.37 and this hub is 0.4.36.", "hub update --version v0.4.36"},
		{"never reported", "", "0.4.36", nil, false, "✗versions", "Your daemon hasn't said which version it is yet. Update hub on that machine, then start its daemon again.", install},
		{"a dev build compares nothing", "0.1.0-3-gabc", "", allOK(), true, "✓versions ✓skill ✓harness ✓daemon", "", ""},
		{"a dev build still wants a version", "", "", nil, false, "✗versions", "Your daemon hasn't said which version it is yet. Update hub on that machine, then start its daemon again.", ""},
		{"a failing check", "0.4.36", "0.4.36", skillFails, false, "✓versions ✗skill ✓harness ✓daemon", "The instructions hub gives your agent are missing or out of date on that machine.", "hub skill install"},
		{"a skipped check isn't proof", "0.4.36", "0.4.36", skipped, false, "✓versions ✓skill ✗harness ✓daemon", "Not checked: an earlier check on your machine failed.", ""},
		{"a check this hub doesn't know", "0.4.36", "0.4.36", []SetupCheck{{"future", StatusFail, "hub future fix"}}, false, "✓versions ✗future", "This check failed on your machine.", "hub future fix"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := HealthOf(tc.version, tc.reported, "https://hub.acme.test", tc.release)
			if h.OK != tc.wantOK || render(h.Checks) != tc.want {
				t.Fatalf("got ok=%v %s, want ok=%v %s", h.OK, render(h.Checks), tc.wantOK, tc.want)
			}
			for _, c := range h.Checks {
				switch {
				case c.OK && (c.Detail != "" || c.Fix != ""):
					t.Errorf("a passing check says nothing more: %+v", c)
				case !c.OK && c.Detail == "":
					t.Errorf("a failing check says why: %+v", c)
				case !c.OK && c.Detail == tc.detail && c.Fix != tc.fix:
					t.Errorf("fix of %s = %q, want %q", c.Key, c.Fix, tc.fix)
				}
			}
			if tc.detail != "" {
				found := false
				for _, c := range h.Checks {
					found = found || c.Detail == tc.detail
				}
				if !found {
					t.Errorf("no check says %q: %+v", tc.detail, h.Checks)
				}
			}
		})
	}
}

func TestInstallCommand(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, url, release, want string }{
		{"a release", "https://hub.acme.test", "0.4.36", install},
		{"a trailing slash", "https://hub.acme.test/", "0.4.36", install},
		{"a dev build has none", "https://hub.acme.test", "", ""},
		{"no public url", "", "0.4.36", ""},
		{"quoted when it needs it", "https://hub.acme.test/a b", "0.4.36", "curl -fsSL 'https://hub.acme.test/a b/install' | sh"},
	} {
		if got := InstallCommand(tc.url, tc.release); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
