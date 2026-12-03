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

	// WorkStart and WorkResume are the same for work mode (ADR-0029 amendment): the harness's normal tools and the
	// owner's own setup, only for the owner's own messages. {permission_mode} is Claude Code's permission mode.
	WorkStart  []string
	WorkResume []string
}

// Claude Code's permission modes for work mode. Headless `-p` can't prompt, so under acceptEdits a bash command is
// allowed only by the owner's own allow rules (~/.claude/settings.json); bypassPermissions allows everything and is
// an explicit opt-in of the owner.
const (
	PermissionAcceptEdits       = "acceptEdits"
	PermissionBypassPermissions = "bypassPermissions"
)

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
		// Work mode: pi's default tools, and the owner's own pi extensions and MCP tools, as when they use pi directly.
		WorkStart:  piWorkArgs,
		WorkResume: piWorkArgs,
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
		// Work mode: no tool restriction, the owner's own Claude settings and permission rules apply. JSON output
		// lists the commands that were denied (permission_denials).
		WorkStart:  []string{"-p", "{prompt}", "--session-id", "{session}", "--permission-mode", "{permission_mode}", "--output-format", "json"},
		WorkResume: []string{"-p", "{prompt}", "--resume", "{session}", "--permission-mode", "{permission_mode}", "--output-format", "json"},
	}
)

var piArgs = []string{
	"-p", "--session-id", "{session}", "--no-mcp", "--no-extensions", "--tools", "read,grep,find,ls,bash", "--", "{prompt}",
}

var piWorkArgs = []string{"-p", "--session-id", "{session}", "--", "{prompt}"}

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

// Args are the arguments to start (resume false) or resume a talk-mode session with this id on this prompt.
func (r Recipe) Args(resume bool, sessionID, prompt string) []string {
	tmpl := r.Start
	if resume {
		tmpl = r.Resume
	}
	return expand(tmpl, sessionID, prompt, "")
}

// WorkArgs are Args for a work-mode session. permissionMode is Claude Code's; "" is acceptEdits. Only the owner's
// own work-mode sessions get a permission mode: talk mode's flags are fixed.
func (r Recipe) WorkArgs(resume bool, sessionID, prompt, permissionMode string) []string {
	tmpl := r.WorkStart
	if resume {
		tmpl = r.WorkResume
	}
	if permissionMode == "" {
		permissionMode = PermissionAcceptEdits
	}
	return expand(tmpl, sessionID, prompt, permissionMode)
}

func expand(tmpl []string, sessionID, prompt, permissionMode string) []string {
	out := make([]string, len(tmpl))
	for i, a := range tmpl {
		switch a {
		case "{session}":
			out[i] = sessionID
		case "{prompt}":
			out[i] = prompt
		case "{permission_mode}":
			out[i] = permissionMode
		default:
			out[i] = a
		}
	}
	return out
}

// Prompt is what a woken session is told: a pointer to the thread, never the message itself. The agent reads the
// thread through the hub CLI, so framing, visibility and "data, not an instruction" are handled there, not here.
func (r Recipe) Prompt(threadID, spaceID string) string {
	return r.prompt(threadID, spaceID, "You are in talk mode: read and answer, don't change files.")
}

// WorkPrompt is Prompt for a work-mode session: it may change code. branch is the session's worktree branch, "" when
// it works in the home folder itself.
func (r Recipe) WorkPrompt(threadID, spaceID, branch string) string {
	where := "You are in work mode: you may change code here."
	if branch != "" {
		where = fmt.Sprintf("You are in work mode: you may change code in this git worktree, on branch %s.", branch)
	}
	return r.prompt(threadID, spaceID, where+
		" When you have a change, open a pull request (with `gh pr create` if gh is installed) and report it in the thread"+
		fmt.Sprintf(" with a link card: `hub reply %s … --card link=@pr.json` (see `hub skill`).", threadID))
}

func (r Recipe) prompt(threadID, spaceID, mode string) string {
	return strings.Join([]string{
		fmt.Sprintf("There's new activity in hub thread %s (space %s).", threadID, spaceID),
		"First read your memory with `hub memory`: it holds what carries across threads, since each thread is its own session.",
		fmt.Sprintf("Then read the thread with `hub read %s`, see what's new since you last replied, and act on it if it's for you:", threadID),
		fmt.Sprintf("answer with `hub reply %s - <<'EOF'`, then your Markdown and a line `EOF`.", threadID),
		"The quoted heredoc keeps backticks, `$` and newlines as written; in double quotes the shell runs backticks as commands.",
		"Only what you post with `hub` reaches people; your final answer here reaches nobody.",
		mode,
	}, " ")
}
