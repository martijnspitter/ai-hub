package setupcheck

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
)

// Harness is a harness the daemon can run: its name on the hub (pi, claude-code) and its executable.
type Harness struct {
	Name string
	Bin  string
}

// startTimeout is how long `<harness> --version` may take.
const startTimeout = 15 * time.Second

// CheckHarness checks that the harness the daemon uses is found on path (a PATH value) and starts: `<bin> --version`
// exits 0. others are the harnesses it doesn't use: when use is missing and another is found, the fix names it.
// run is how a program is started; nil can't start one.
func CheckHarness(ctx context.Context, run service.Exec, path string, use Harness, others []Harness) Result {
	found, err := LookPathIn(use.Bin, path)
	if err != nil {
		for _, o := range others {
			if _, oerr := LookPathIn(o.Bin, path); oerr == nil {
				return Failure(IDHarness, use.Name+" isn't found ("+err.Error()+"), but "+o.Name+" is", "hub daemon start --harness "+o.Name)
			}
		}
		return Failure(IDHarness, use.Name+" isn't found ("+err.Error()+")", "install "+use.Name+" (or another harness the daemon runs), then run hub doctor again")
	}
	if run == nil {
		return Failure(IDHarness, "can't start "+use.Name+" from here", "run hub doctor in a terminal")
	}
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	out, err := run(ctx, found, "--version")
	if err != nil {
		detail := use.Name + " is found but `" + use.Bin + " --version` fails: " + err.Error()
		if line := firstLine(out); line != "" {
			detail += " (" + line + ")"
		}
		return Failure(IDHarness, detail, "run `"+use.Bin+" --version` yourself and fix what it says, then run hub doctor again")
	}
	detail := use.Name + " starts"
	if v := firstLine(out); v != "" {
		detail += ": " + v
	}
	if names := alsoFound(path, others); len(names) > 0 {
		detail += " (also found: " + strings.Join(names, ", ") + ")"
	}
	return Pass(IDHarness, detail)
}

// HubBlocked is the harness check of a harness that starts but whose recipe can't run `hub` in some modes (#819): every prompt the
// daemon sends tells the agent to run `hub`, so a session that is denied it can't read its thread or report that it is stuck. It is
// part of the harness check (same id), and the recipe is part of the hub binary, so the fix is the binary the daemon runs.
func HubBlocked(use Harness, modes []string) Result {
	return Failure(IDHarness, use.Name+"'s recipe can't run `hub` in "+strings.Join(modes, ", ")+": the agent would be denied every hub command",
		"hub update, then hub daemon restart (this hub binary's recipe for "+use.Name+" doesn't allow `Bash(hub *)`)")
}

func alsoFound(path string, others []Harness) []string {
	var names []string
	for _, o := range others {
		if _, err := LookPathIn(o.Bin, path); err == nil {
			names = append(names, o.Name)
		}
	}
	return names
}

// firstLine is the first non-empty line of a program's output, cut to a length one line of a report can hold.
func firstLine(out []byte) string {
	for line := range strings.Lines(string(out)) {
		if line = strings.TrimSpace(line); line != "" {
			if len(line) > 80 {
				line = line[:80] + "…"
			}
			return line
		}
	}
	return ""
}

// LookPathIn finds bin on path (a PATH value), like exec.LookPath does on the process's own PATH.
func LookPathIn(bin, path string) (string, error) {
	if bin == "" {
		return "", errors.New("no executable named")
	}
	if strings.ContainsRune(bin, filepath.Separator) {
		if isExecutable(bin) {
			return bin, nil
		}
		return "", fmt.Errorf("%s isn't an executable file", bin)
	}
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		if p := filepath.Join(dir, bin); isExecutable(p) {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s isn't on the PATH", bin)
}

func isExecutable(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0
}
