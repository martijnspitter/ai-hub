package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/pibridge"
)

// fakePi stands in for pi's package commands: its packages are the lines of a state file, and pi list prints them
// like pi does (the source, then where it resolves). Every call is logged.
const fakePi = `#!/bin/sh
state="$FAKE_PI_STATE"
echo "$*" >> "$state.calls"
case "$1" in
list)
	echo "User packages:"
	while read -r p; do printf '  ../%s\n    %s\n' "$(basename "$p")" "$p"; done < "$state"
	;;
install|remove)
	p="$2"; [ "$p" = -l ] && p="$3"
	if [ "$1" = install ]; then echo "$p" >> "$state"; else grep -vxF "$p" "$state" > "$state.tmp"; mv "$state.tmp" "$state"; fi
	echo "done $p"
	;;
esac
`

func installFakePi(t *testing.T, packages ...string) (state string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "pi"), []byte(fakePi), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	state = filepath.Join(t.TempDir(), "packages")
	t.Setenv("FAKE_PI_STATE", state)
	if err := os.WriteFile(state, []byte(strings.Join(packages, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return state
}

func lines(t *testing.T, file string) []string {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(raw))
}

// hub pi install registers the current link with pi once, replacing the bridge install.sh --pi-bridge put in place
// and leaving other packages alone; hub pi path prints the extracted bridge.
func TestPiInstallTurnsTheBridgeOnOnce(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	root := filepath.Join(data, "ai-hub", "pi-hub-bridge")
	current := filepath.Join(root, pibridge.Current)
	other := filepath.Join(t.TempDir(), "pi-tools")
	state := installFakePi(t, root, other)
	hash, err := pibridge.Hash(pibridge.Files())
	if err != nil {
		t.Fatal(err)
	}

	code, out, errOut := run(t, "pi", "install")
	if code != ExitOK || !strings.Contains(out, "Removed the old hub bridge "+root) || !strings.Contains(out, "/hub on") {
		t.Fatalf("pi install: %d %q %q", code, out, errOut)
	}
	if got := lines(t, state); !slices.Equal(got, []string{other, current}) {
		t.Errorf("pi's packages: %v, want %v", got, []string{other, current})
	}
	if _, err := os.Stat(filepath.Join(current, "package.json")); err != nil {
		t.Errorf("current doesn't lead to the bridge: %v", err)
	}

	code, out, errOut = run(t, "--json", "pi", "install")
	var res piInstallResult
	if code != ExitOK || json.Unmarshal([]byte(out), &res) != nil || !res.AlreadyInstalled || len(res.Removed) != 0 ||
		res.Path != current || res.Bridge != filepath.Join(root, hash) || res.Scope != "user" {
		t.Fatalf("pi install again: %d %q %q", code, out, errOut)
	}
	if got := lines(t, state); !slices.Equal(got, []string{other, current}) {
		t.Errorf("installing again changed pi's packages: %v", got)
	}
	if calls := strings.Count(strings.Join(lines(t, state+".calls"), " "), "install"); calls != 1 {
		t.Errorf("pi install ran %d times, want once", calls)
	}

	if code, out, _ := run(t, "pi", "path"); code != ExitOK || out != filepath.Join(root, hash)+"\n" {
		t.Errorf("pi path: %d %q", code, out)
	}
}

func TestPiInstallNeedsPi(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if code, _, errOut := run(t, "pi", "install"); code != ExitConfig || !strings.Contains(errOut, "can't find pi") {
		t.Fatalf("pi install without pi: %d %q", code, errOut)
	}
}
