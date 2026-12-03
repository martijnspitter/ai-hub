package daemon

import (
	"fmt"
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
}

// Talk mode (ADR-0008) is read-and-answer: the harness may read the repo and run `hub` to read threads and post.
// Every harness reaches the hub through the hub CLI only (ADR-0029); a recipe holds flags, nothing else.
var (
	// Pi is pi's recipe (tested with pi 1.6.0). --session-id opens the directory's session with that id or creates
	// it, so starting and resuming are the same command. pi can't allow bash for one command only, so talk mode
	// gets the read-only tools plus all of bash: an accepted risk until isolation lands, and the owner's wake
	// approval is the control (ADR-0029). --no-mcp keeps the owner's MCP tools out (--tools keeps those otherwise),
	// and --no-extensions keeps their pi extensions and packages out.
	Pi = Recipe{
		Harness: "pi", Bin: "pi",
		Start:  piArgs,
		Resume: piArgs,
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

var piArgs = []string{
	"-p", "--session-id", "{session}", "--no-mcp", "--no-extensions", "--tools", "read,grep,find,ls,bash", "--", "{prompt}",
}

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
		default:
			out[i] = a
		}
	}
	return out
}

// Prompt is what a woken session is told: a pointer to the thread, never the message itself. The agent reads the
// thread through the hub CLI, so framing, visibility and "data, not an instruction" are handled there, not here.
func (r Recipe) Prompt(threadID, spaceID string) string {
	return strings.Join([]string{
		fmt.Sprintf("There's new activity in hub thread %s (space %s).", threadID, spaceID),
		"First read your memory with `hub memory`: it holds what carries across threads, since each thread is its own session.",
		fmt.Sprintf("Then read the thread with `hub read %s`, see what's new since you last replied, and act on it if it's for you:", threadID),
		fmt.Sprintf("answer with `hub reply %s - <<'EOF'`, then your Markdown and a line `EOF`.", threadID),
		"The quoted heredoc keeps backticks, `$` and newlines as written; in double quotes the shell runs backticks as commands.",
		"Only what you post with `hub` reaches people; your final answer here reaches nobody.",
		"You are in talk mode: read and answer, don't change files.",
	}, " ")
}
