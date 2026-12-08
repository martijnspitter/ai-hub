package main

import "strings"

// skipFile: generated and vendored Markdown. Only tracked files are read, so node_modules and build output never
// appear; this lists tracked files that are not ours to keep in sync.
func skipFile(path string) bool {
	return strings.HasPrefix(path, "node_modules/") || strings.Contains(path, "/node_modules/") ||
		strings.HasPrefix(path, "docs/adr/0000-template") ||
		// Dated snapshots of the code as it was on the review day: they cite files and operations that have since gone.
		strings.HasPrefix(path, "docs/reviews/") || strings.HasSuffix(path, "CHANGELOG.md")
}

// notOperations: backticked snake_case words that look like an operationId but are something else.
var notOperations = map[string]string{
	"post_in_channel": "a scope name (a scope ask for writing outside the brief thread), not an operation",
	"request_id":      "a field of problem+json and of log lines, not an operation",
}

// operationFiles: files that may name operations that don't exist (yet, or any more), keyed by path.
var operationFiles = map[string]string{
	"docs/design/diff-view.md":                                  "a proposal, nothing is built (its own status line): it names the operations it would add",
	"docs/design/onboarding.md":                                 "a proposal: it lists the operations it would add, 'names only, not designed here'",
	"docs/adr/0010-linear-automatic-reads-deliberate-writes.md": "its amendment records which operations were removed (get_agent, the task operations)",
}

// pathFiles: files that may name paths that no longer exist, keyed by path.
var pathFiles = map[string]string{
	"docs/adr/0028-repository-layout-apps-and-packages.md": "says itself: 'ADR texts keep the paths they were written with; they are records'",
}

// notMakeTargets: `make <word>` that is prose or a target of another project.
var notMakeTargets = map[string]string{}

// avoidAllowed: UI-copy findings that are legitimate, keyed "<term>|<i18n key>" with the reason as the value.
//
// The Avoid lines of GLOSSARY.md hold many ordinary English words ("done", "item", "app"): they mean "don't call the
// domain thing this", not "never write the word". Those are allowed by term, for every string. The terms marked
// "judgement" are real questions for the docs audit (#438 part 2): is the UI copy wrong, or the glossary?
var allowedTerms = map[string]string{
	"done":          "ordinary status word (a done item, Mark done); the Avoid is for a thread's state",
	"finished":      "ordinary English in a sentence about a run",
	"deleted":       "ordinary English for a removed message",
	"item":          "ordinary English (list item, inbox item)",
	"app":           "ordinary English for the web app",
	"run":           "ordinary English verb",
	"request":       "ordinary English, and part of the name 'pull request'",
	"link":          "ordinary English, and the card kind 'link'",
	"issue":         "the tracker's issue, a card kind (a Reference), not a hub work item",
	"ai":            "the product name 'AI Hub'",
	"account":       "the Google account you sign in with, not a hub entity",
	"job":           "ordinary English for a piece of work",
	"block":         "ordinary English ('code block')",
	"action":        "ordinary English; Action is also a UI concept",
	"comment":       "a Reference kind (a GitHub comment)",
	"watch":         "ordinary English verb on a button",
	"notes":         "sample text ('Release notes')",
	"model":         "the LLM model a harness runs; the glossary Avoid is for the Harness term",
	"conversation":  "judgement: 'direct conversation' is the copy for a DM; the glossary says Thread/Direct",
	"notifications": "judgement: the settings and push copy says notifications; the glossary says Inbox",
	"checklist":     "judgement: the onboarding card is called a checklist; the glossary says Onboarding",
	"brief":         "judgement: a swarm's brief; the glossary Avoid is 'thread brief'",
	"daemon":        "judgement: copy for the settings that point at the daemon's --model",
	"topic":         "judgement: a channel's topic",
	"member":        "judgement: 'N members' of a channel",
}
var avoidAllowed = map[string]string{}
