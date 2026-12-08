package transcript

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// validID is what a harness's session id may look like. The id comes from the hub and goes into a file pattern, so
// anything else (a path separator, a glob) is refused.
var validID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// Roots are where a machine's harness transcripts live.
type Roots struct {
	Home        string // the user's home
	CacheDir    string // the user cache dir: the daemon's sandbox homes live in <CacheDir>/ai-hub/sandbox
	ClaudeDir   string // CLAUDE_CONFIG_DIR, else <Home>/.claude
	PiAgentDir  string // PI_CODING_AGENT_DIR, else <Home>/.pi/agent
	SandboxRoot string // default <CacheDir>/ai-hub/sandbox
}

// DefaultRoots reads them from the environment.
func DefaultRoots() Roots {
	r := Roots{ClaudeDir: os.Getenv("CLAUDE_CONFIG_DIR"), PiAgentDir: os.Getenv("PI_CODING_AGENT_DIR")}
	r.Home, _ = os.UserHomeDir()
	r.CacheDir, _ = os.UserCacheDir()
	return r.fill()
}

func (r Roots) fill() Roots {
	if r.ClaudeDir == "" && r.Home != "" {
		r.ClaudeDir = filepath.Join(r.Home, ".claude")
	}
	if r.PiAgentDir == "" && r.Home != "" {
		r.PiAgentDir = filepath.Join(r.Home, ".pi", "agent")
	}
	if r.SandboxRoot == "" && r.CacheDir != "" {
		r.SandboxRoot = filepath.Join(r.CacheDir, "ai-hub", "sandbox")
	}
	return r
}

// Find looks for the transcript of the harness session resumeID: in the harness's own folder, and where an isolated
// (sandboxed) session of the daemon wrote it. It returns the path, or the patterns it tried.
func Find(harness, resumeID string, roots Roots) (path string, tried []string, err error) {
	if !validID.MatchString(resumeID) {
		return "", nil, fmt.Errorf("the session's resume id %q isn't one this command reads", resumeID)
	}
	roots = roots.fill()
	var patterns []string
	switch harness {
	case HarnessClaudeCode:
		// Claude Code keeps <config>/projects/<working directory, slashes as dashes>/<id>.jsonl.
		for _, dir := range []string{roots.ClaudeDir, join(roots.SandboxRoot, HarnessClaudeCode, "claude")} {
			patterns = append(patterns, join(dir, "projects", "*", resumeID+".jsonl"))
		}
	case HarnessPi:
		// pi keeps <agent dir>/sessions/<working directory>/<timestamp>_<id>.jsonl.
		for _, dir := range []string{roots.PiAgentDir, join(roots.SandboxRoot, HarnessPi)} {
			patterns = append(patterns, join(dir, "sessions", "*", "*_"+resumeID+".jsonl"))
		}
	default:
		return "", nil, fmt.Errorf("no transcript reader for harness %q (known: %s, %s)", harness, HarnessClaudeCode, HarnessPi)
	}
	for _, p := range patterns {
		if strings.HasPrefix(p, string(filepath.Separator)+string(filepath.Separator)) || !filepath.IsAbs(p) {
			continue // a root that isn't known on this machine
		}
		tried = append(tried, p)
		if m, _ := filepath.Glob(p); len(m) > 0 {
			return m[0], tried, nil
		}
	}
	return "", tried, nil
}

// join is filepath.Join, but empty when the base is unknown.
func join(base string, elem ...string) string {
	if base == "" {
		return ""
	}
	return filepath.Join(append([]string{base}, elem...)...)
}
