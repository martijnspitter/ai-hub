package transcript

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The order of a turn (#608): when a person's message asks an agent to do something, the agent first says in the thread
// what it will do, then acts. The daemon reads the turn's tool calls from the harness's own transcript and reports,
// when a side-effecting call came before the first reply into that thread, the fact and the tool's name. Nothing of
// the transcript leaves the machine (ADR-0012): ActedBeforeSaying returns a tool name and nothing else.

// Size is how long the file at path is, 0 when there is none (yet): where a turn's own lines start.
func Size(path string) int64 {
	if path == "" {
		return 0
	}
	st, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return st.Size()
}

// ItemsSince parses the transcript at path from byte offset on: what a turn added to it.
func ItemsSince(harness, path string, offset int64) ([]Item, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, line := range bytes.Split(b, []byte("\n")) {
		if line = bytes.TrimSpace(line); len(line) > 0 {
			items = append(items, Parse(harness, line)...)
		}
	}
	return items, nil
}

// ActedBeforeSaying reports the tool of the first side-effecting call of the turn's items when it comes before the
// first `hub reply` into the thread: replyTo are the message ids a reply into it may name (the thread's root, the
// message that woke the agent). Read-only calls never count, and a turn that never replies counts as acting only
// when it did something. Unknown tools don't count: the list of what does is short, explicit and in this file.
func ActedBeforeSaying(items []Item, thread string, replyTo []string) (tool string, acted bool) {
	var outputs []Item // the n-th result belongs to the n-th tool call
	for _, it := range items {
		if it.Kind == Result {
			outputs = append(outputs, it)
		}
	}
	n := -1
	for _, it := range items {
		if it.Kind != Tool {
			continue
		}
		n++
		sc := scope{replyTo: replyTo, thread: thread}
		if n < len(outputs) {
			sc.out, sc.hasOut, sc.failed = outputs[n].Text, true, outputs[n].IsErr
		}
		switch effectOf(it, sc) {
		case saysIt:
			return "", false
		case changesThings:
			return it.Name, true
		}
	}
	return "", false
}

// scope is what a call's effect is read against: the message ids a reply into the turn's thread may name, the thread,
// and what the call printed. `hub reply` prints which thread it replied in, which settles a reply to any message of
// the thread; with no output (not recorded yet) only the named ids count.
type scope struct {
	replyTo []string
	thread  string
	out     string
	hasOut  bool
	failed  bool
}

type effect int

const (
	nothing       effect = iota // reads, looks, thinks
	saysIt                      // a reply into the thread
	changesThings               // writes a file, runs a command that changes things, writes to the hub
)

// effectOf is what one tool call does. Editing tools change things; the shell is read command by command.
func effectOf(it Item, sc scope) effect {
	switch strings.ToLower(it.Name) {
	case "edit", "write", "multiedit", "notebookedit", "notebook_edit", "apply_patch", "str_replace_editor":
		return changesThings
	case "bash":
		return commandEffect(it.Arg, sc)
	}
	return nothing
}

// commandEffect reads a shell command line one command at a time, in order: the first that isn't read-only decides.
func commandEffect(line string, sc scope) effect {
	for _, seg := range splitCommands(stripHeredocs(line)) {
		if e := segmentEffect(seg, sc); e != nothing {
			return e
		}
	}
	return nothing
}

// stripHeredocs drops the bodies of here-documents: they are text for a command (a reply's Markdown), not commands.
func stripHeredocs(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	end := ""
	for _, l := range lines {
		if end != "" {
			if strings.TrimSpace(l) == end {
				end = ""
			}
			continue
		}
		out = append(out, l)
		if i := strings.Index(l, "<<"); i >= 0 && !strings.HasPrefix(l[i:], "<<<") {
			word := strings.TrimLeft(l[i+2:], "-~ ")
			if f := strings.Fields(word); len(f) > 0 {
				end = strings.Trim(f[0], `'"\`)
			}
		}
	}
	return strings.Join(out, "\n")
}

// splitCommands splits a command line at ; && || | & and newlines outside quotes.
func splitCommands(s string) []string {
	var segs []string
	var cur strings.Builder
	quote := rune(0)
	flush := func() {
		if t := strings.TrimSpace(cur.String()); t != "" {
			segs = append(segs, t)
		}
		cur.Reset()
	}
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case quote != 0:
			if c == '\\' && quote == '"' && i+1 < len(rs) {
				cur.WriteRune(c)
				i++
				c = rs[i]
			} else if c == quote {
				quote = 0
			}
			cur.WriteRune(c)
		case c == '\'' || c == '"':
			quote = c
			cur.WriteRune(c)
		case c == '\\' && i+1 < len(rs):
			cur.WriteRune(c)
			i++
			cur.WriteRune(rs[i])
		case c == '&' && (i > 0 && rs[i-1] == '>' || i+1 < len(rs) && rs[i+1] == '>'):
			cur.WriteRune(c) // &> and >& are redirects, not separators
		case c == ';' || c == '\n' || c == '|' || c == '&':
			flush()
		default:
			cur.WriteRune(c)
		}
	}
	flush()
	return segs
}

func segmentEffect(seg string, sc scope) effect {
	words := strings.Fields(seg)
	for len(words) > 0 && isAssignment(words[0]) {
		words = words[1:]
	}
	if len(words) == 0 {
		return nothing
	}
	name := filepath.Base(words[0])
	args := words[1:]
	if name == "hub" {
		return hubEffect(args, sc)
	}
	if writesFile(seg) {
		return changesThings
	}
	// A command run inside another counts like one run on its own: `cat $(git rev-parse --show-toplevel)/x` only reads.
	for _, m := range substitution.FindAllStringSubmatch(seg, -1) {
		if e := commandEffect(m[1]+m[2], sc); e != nothing {
			return changesThings
		}
	}
	if readOnlyCommand(name, args) {
		return nothing
	}
	return changesThings
}

var substitution = regexp.MustCompile("\\$\\(([^()]*)\\)|`([^`]*)`")

func isAssignment(w string) bool {
	i := strings.IndexByte(w, '=')
	if i <= 0 {
		return false
	}
	for _, r := range w[:i] {
		if r != '_' && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// writesFile is a redirect to anything but /dev/null or another descriptor, outside quotes.
func writesFile(seg string) bool {
	quote := rune(0)
	rs := []rune(seg)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '>':
			j := i + 1
			for j < len(rs) && (rs[j] == '>' || rs[j] == '|') {
				j++
			}
			if j < len(rs) && rs[j] == '&' {
				i = j
				continue
			}
			rest := strings.TrimSpace(string(rs[j:]))
			if !strings.HasPrefix(rest, "/dev/null") {
				return true
			}
			i = j
		}
	}
	return false
}

// readOnlyCommands are the commands that only look. Anything else (make, go, npm, rm, mv, cp, git commit, a script) is
// taken to change things.
var readOnlyCommands = []string{
	"cat", "ls", "head", "tail", "wc", "grep", "egrep", "fgrep", "rg", "pwd", "echo", "printf", "which", "type", "stat", "file",
	"tree", "date", "sort", "uniq", "cut", "tr", "diff", "cmp", "jq", "basename", "dirname", "realpath", "readlink", "test", "[",
	"true", "false", "cd", "sleep", "printenv", "uname", "whoami", "id", "hostname", "du", "df", "ps", "nl", "column", "less", "more",
}

func readOnlyCommand(name string, args []string) bool {
	switch name {
	case "find":
		return !slices.ContainsFunc(args, func(a string) bool {
			return slices.Contains([]string{"-delete", "-exec", "-execdir", "-ok", "-okdir", "-fprint", "-fprintf", "-fls"}, a)
		})
	case "sed":
		return !slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "-i") || a == "--in-place" })
	case "git":
		return gitReadOnly(args)
	case "gh":
		return ghReadOnly(args)
	}
	return slices.Contains(readOnlyCommands, name)
}

// firstWord is the first argument that isn't a flag, skipping the flags that take a value before git's subcommand.
func subcommand(args []string, takesValue ...string) (string, []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if slices.Contains(takesValue, a) {
			i++
			continue
		}
		if strings.HasPrefix(a, "-") {
			continue
		}
		return a, args[i+1:]
	}
	return "", nil
}

func gitReadOnly(args []string) bool {
	sub, rest := subcommand(args, "-C", "-c", "--git-dir", "--work-tree")
	switch sub {
	case "status", "log", "diff", "show", "rev-parse", "ls-files", "grep", "blame", "describe", "shortlog", "cat-file", "ls-tree",
		"merge-base", "rev-list", "name-rev", "reflog", "diff-tree", "show-ref", "for-each-ref", "check-ignore", "whatchanged":
		return true
	case "branch", "tag", "remote", "stash", "worktree", "config":
		// Only their listing forms: no argument that names something to create, change or delete.
		for _, a := range rest {
			if !strings.HasPrefix(a, "-") && !slices.Contains([]string{"list", "show", "get-url"}, a) {
				return false
			}
			if slices.Contains([]string{"-d", "-D", "-m", "-M", "-c", "-C", "--delete", "--set-upstream-to", "--unset-upstream", "--edit", "--unset", "--add", "--replace-all"}, a) {
				return false
			}
		}
		return sub != "stash" || (len(rest) > 0 && rest[0] == "list")
	}
	return false
}

func ghReadOnly(args []string) bool {
	group, rest := subcommand(args)
	if group == "api" {
		return !slices.ContainsFunc(rest, func(a string) bool {
			return slices.Contains([]string{"-X", "--method", "-f", "-F", "--field", "--raw-field", "--input"}, a)
		})
	}
	verb, _ := subcommand(rest)
	if group == "auth" || group == "status" {
		return verb == "status" || group == "status"
	}
	return slices.Contains([]string{"view", "list", "status", "checks", "diff"}, verb)
}

// hubReadOnly are the hub commands that only read (the CLI's own command names). `hub memory`, `hub overview`,
// `hub channels`, `hub skill`, `hub swarm`, `hub sessions`, `hub session` and `hub ask` read unless given a verb that writes.
var hubReadOnly = []string{
	"read", "inbox", "whoami", "status", "search", "agents", "asks", "conversations", "repos", "runners", "info",
	"onboarding", "version", "usage", "wait", "watch", "help", "tokens",
}

var hubWriteVerbs = map[string][]string{
	"memory":   {"add", "edit", "remove"},
	"overview": {"set"},
	"channels": {"create", "join", "leave"},
	"skill":    {"install", "uninstall"},
	"swarm":    {"start", "add", "stop"},
	"sessions": {"restart"},
	"ask":      {"create", "answer"},
	"session":  {},
}

// hubEffect reads one `hub` command: a reply into the thread says what the turn will do; reading doesn't count;
// everything else is a write to the hub.
func hubEffect(args []string, sc scope) effect {
	sub, rest := subcommand(args, "--server")
	if sub == "reply" {
		for _, a := range rest {
			if slices.Contains(sc.replyTo, strings.Trim(a, `'"`)) {
				return saysIt
			}
		}
		if sc.hasOut && !sc.failed && sc.thread != "" && strings.Contains(sc.out, sc.thread) {
			return saysIt // a reply to another message of the thread
		}
		return changesThings // a reply elsewhere is posting elsewhere
	}
	if slices.Contains(hubReadOnly, sub) {
		return nothing
	}
	if verbs, ok := hubWriteVerbs[sub]; ok {
		for _, a := range rest {
			if slices.Contains(verbs, a) {
				return changesThings
			}
		}
		return nothing
	}
	return changesThings
}
