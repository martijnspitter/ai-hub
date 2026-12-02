package daemon

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Recipe is how to run one harness headless, with its stable command-line options only: the adapter is a command
// template, not an integration (#14). Start starts a new session with a known id, Resume continues it; both run one
// turn on a prompt and exit, 0 meaning success. Stopping a turn is stopping the process; a session's state is
// what the daemon reports on the hub.
type Recipe struct {
	Harness string   // the harness's name on the hub (thread sessions, HUB_HARNESS): pi, claude-code
	Bin     string   // the executable
	Start   []string // arguments for a new session; {session} is the session id, {prompt} the prompt
	Resume  []string // arguments to resume it
	// HubTools are the tools the session reaches the hub with, from the pi hub bridge (#127); none: it runs the
	// hub CLI (Claude Code's Bash(hub *)).
	HubTools []string
	// Extension is the pi hub bridge's directory ({extension}) that provides HubTools; hub daemon sets it.
	Extension string
}

// Talk mode (ADR-0008) is read-only: the harness may read the repo and run `hub` to read threads and post, and
// nothing else, where the harness can say so.
var (
	// Pi is pi's recipe (tested with pi 1.6.0). --session-id opens the directory's session with that id or creates
	// it, so starting and resuming are the same command. pi can't allow bash for one command only, so talk mode
	// has no bash: the read-only tools plus the bridge's hub_* tools (-e loads it; they're registered inactive and
	// --tools enables them), and no MCP tools (--tools keeps those otherwise).
	Pi = Recipe{
		Harness: "pi", Bin: "pi",
		Start:    piArgs,
		Resume:   piArgs,
		HubTools: piHubTools,
	}
	// ClaudeCode is Claude Code's recipe (tested with Claude Code 2.1.322). Talk mode: only Read, Grep, Glob and
	// Bash are available, Bash only for `hub …`, and anything else is denied without asking (dontAsk). The prompt
	// goes right after -p: --tools and --allowedTools take several values.
	ClaudeCode = Recipe{
		Harness: "claude-code", Bin: "claude",
		Start: []string{
			"-p", "{prompt}", "--session-id", "{session}", "--permission-mode", "dontAsk",
			"--tools", "Read,Grep,Glob,Bash", "--allowedTools", "Read,Grep,Glob,Bash(hub *)",
		},
		Resume: []string{
			"-p", "{prompt}", "--resume", "{session}", "--permission-mode", "dontAsk",
			"--tools", "Read,Grep,Glob,Bash", "--allowedTools", "Read,Grep,Glob,Bash(hub *)",
		},
	}
)

var (
	piHubTools = []string{"hub_read", "hub_reply", "hub_post", "hub_dm", "hub_inbox"}
	piArgs     = []string{
		"-p", "--session-id", "{session}", "-e", "{extension}", "--no-mcp",
		"--tools", "read,grep,find,ls," + strings.Join(piHubTools, ","), "--", "{prompt}",
	}
)

// Recipes are the harnesses hub daemon runs, by name.
var Recipes = map[string]Recipe{Pi.Harness: Pi, ClaudeCode.Harness: ClaudeCode}

// HarnessNames lists the harnesses hub daemon runs.
func HarnessNames() []string {
	names := make([]string, 0, len(Recipes))
	for name := range Recipes {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Args are the arguments to start (resume false) or resume a session with this id on this prompt.
func (r Recipe) Args(resume bool, sessionID, prompt string) []string {
	tmpl := r.Start
	if resume {
		tmpl = r.Resume
	}
	out := make([]string, len(tmpl))
	for i, a := range tmpl {
		switch a {
		case "{session}":
			out[i] = sessionID
		case "{prompt}":
			out[i] = prompt
		case "{extension}":
			out[i] = r.Extension
		default:
			out[i] = a
		}
	}
	return out
}

// Prompt is what a woken session is told: a pointer to the thread, never the message itself. The agent reads the
// thread through the hub CLI or the bridge's hub_* tools, so framing, visibility and "data, not an instruction" are
// handled there, not here.
func (r Recipe) Prompt(threadID, spaceID string) string {
	read, reply, post := fmt.Sprintf("`hub read %s`", threadID), fmt.Sprintf("`hub reply %s \"…\"`", threadID), "`hub`"
	if len(r.HubTools) > 0 {
		read, reply, post = fmt.Sprintf("the hub_read tool (ref %s)", threadID), fmt.Sprintf("the hub_reply tool (thread %s)", threadID), "the hub_* tools"
	}
	return strings.Join([]string{
		fmt.Sprintf("There's new activity in hub thread %s (space %s).", threadID, spaceID),
		fmt.Sprintf("Read it with %s, see what's new since you last replied, and act on it if it's for you:", read),
		fmt.Sprintf("answer with %s.", reply),
		fmt.Sprintf("Only what you post with %s reaches people; your final answer here reaches nobody.", post),
		"You are in talk mode: read and answer, don't change files.",
	}, " ")
}

// DefaultPiBridge is where `install.sh --pi-bridge` installs the pi hub bridge.
func DefaultPiBridge() string {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, _ := os.UserHomeDir()
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "ai-hub", "pi-hub-bridge")
}

// ErrBridgeLacksTools means the pi hub bridge in a directory doesn't provide the recipe's hub tools (missing, or
// from a release before #127): the daemon doesn't run pi then, rather than fall back to bash.
var ErrBridgeLacksTools = errors.New("the pi hub bridge doesn't provide the hub tools talk mode needs")

// CheckBridge returns the bridge's absolute directory when its package.json declares every one of the recipe's
// HubTools (`aiHub.tools`, which the bridge's tests keep equal to the tools it registers).
func (r Recipe) CheckBridge(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(filepath.Join(abs, "package.json"))
	if err != nil {
		return "", fmt.Errorf("%w: no pi hub bridge in %s (%w)", ErrBridgeLacksTools, abs, err)
	}
	var pkg struct {
		AIHub struct {
			Tools []string `json:"tools"`
		} `json:"aiHub"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return "", fmt.Errorf("%w: %s/package.json: %w", ErrBridgeLacksTools, abs, err)
	}
	for _, tool := range r.HubTools {
		if !slices.Contains(pkg.AIHub.Tools, tool) {
			return "", fmt.Errorf("%w: the bridge in %s lacks %s", ErrBridgeLacksTools, abs, tool)
		}
	}
	return abs, nil
}
