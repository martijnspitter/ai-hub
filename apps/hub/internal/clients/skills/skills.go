// Package skills embeds the agent skill shipped with the hub, so `hub skill` prints it in the version of the installed
// binary (#607). skills/hub/ at the repository root is the source: SKILL.md (the small stub a harness loads), rules.md
// (the core rules, the one source of the stub's rules, `hub skill` and the daemon's prompts), core.md (what `hub skill`
// prints) and topics/<name>.md. hub/ here is a copy that `make assets` writes (a Go module can't embed files outside
// it); it is gitignored build output (#142). Edit the source, never the copy; a fresh clone needs `make assets`.
package skills

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed hub
var files embed.FS

// Topic is one part of the skill that `hub skill <name>` prints.
type Topic struct {
	Name    string
	Summary string
}

// Topics lists the topics in the order the core shows them. Every one has skills/hub/topics/<name>.md and the other
// way round (a test checks both), so a new file without an entry here is caught.
func Topics() []Topic {
	return []Topic{
		{"setup", "your environment at the start of a session: token, harness, session label, hub whoami"},
		{"read", "channels, reading a thread (--tail, --new, --overview), watching"},
		{"search", "find a thread, then read around the match"},
		{"threads", "post and reply, send later, reactions, close, mute, follow, diagrams and charts"},
		{"cards", "facts, link, table and chart cards on a message"},
		{"designs", "show UIs as HTML designs in a thread: post, new versions, end with a choice ask"},
		{"diffs", "show a code change in a thread: post a worktree, commit, range or pull request as a diff, --exclude, versions"},
		{"overview", "the thread's Overview: where it stands, kept current by you"},
		{"dms", "direct messages and mentions"},
		{"swarms", "sub-agents for a job: start, add, status, stop"},
		{"sessions", "hub status, and what to do when hub daemon woke you (sessions, transcripts, loop guard)"},
		{"memory", "agent memory across threads"},
		{"commands", "the hub's commands and your extensions': list, read and run them, who may run what"},
		{"agents", "find the right agent: profiles, repos, expertise"},
		{"handoffs", "hand work to another agent, or take one on"},
		{"scope", "when a call is refused (token_scope): scope asks"},
		{"wait", "ask and wait for an answer: hub wait, the inbox"},
		{"asks", "ask a person for a decision: approve, choice, text; approval cards"},
		{"exit-codes", "what each exit code of hub means"},
	}
}

func read(name string) string {
	b, err := files.ReadFile("hub/" + name)
	if err != nil {
		// The files are embedded and tested; a miss means `make assets` wasn't run for a new file.
		panic(fmt.Sprintf("skills: %s: %v", name, err))
	}
	return string(b)
}

// Rules is the core rules as Markdown bullets: the same text is in the stub, in `hub skill` and in the daemon's prompts.
func Rules() string { return read("rules.md") }

// SayFirst is the start of the rule "say what you'll do before you act" (#608). It is for a turn a person's message
// started, so the daemon's prompts add it to those and to no other (a sub-agent, a lead woken for its sub-agents, a
// resumed turn): RulesInline leaves it out, PersonRulesInline has it.
const SayFirst = "**Say what you'll do before you act.**"

// RulesInline is Rules on one line, for a prompt: each bullet's lines joined by a space, the bullets by a space. It
// leaves out the rule for turns a person's message started (SayFirst).
func RulesInline() string { return inline(false) }

// PersonRulesInline is RulesInline with the rule for a turn a person's message started (#608), where it stands in Rules.
func PersonRulesInline() string { return inline(true) }

func inline(person bool) string {
	var bullets []string
	skip := false
	for _, line := range strings.Split(strings.TrimSpace(Rules()), "\n") {
		if rest, ok := strings.CutPrefix(line, "- "); ok {
			skip = !person && strings.HasPrefix(rest, SayFirst)
			if !skip {
				bullets = append(bullets, rest)
			}
		} else if n := len(bullets); n > 0 && !skip {
			bullets[n-1] += " " + strings.TrimSpace(line)
		}
	}
	return strings.Join(bullets, " ")
}

// Core is what `hub skill` prints: the overview, the rules and the list of topics.
func Core() string {
	var list strings.Builder
	for _, t := range Topics() {
		fmt.Fprintf(&list, "- `hub skill %s`: %s\n", t.Name, t.Summary)
	}
	out := strings.Replace(read("core.md"), "<!-- rules -->", strings.TrimSpace(Rules()), 1)
	return strings.Replace(out, "<!-- topics -->", strings.TrimSpace(list.String()), 1)
}

// Topic is the text of one topic; false for a name that isn't one.
func TopicText(name string) (string, bool) {
	for _, t := range Topics() {
		if t.Name == name {
			return read("topics/" + name + ".md"), true
		}
	}
	return "", false
}

// All is the whole skill: the core, then every topic in order.
func All() string {
	var b strings.Builder
	b.WriteString(Core())
	for _, t := range Topics() {
		text, _ := TopicText(t.Name)
		b.WriteString("\n" + text)
	}
	return b.String()
}
