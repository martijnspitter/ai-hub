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
	"post_in_channel":        "a scope name (a scope ask for writing outside the brief thread), not an operation",
	"request_id":             "a field of problem+json and of log lines, not an operation",
	"open_asks":              "a thread overview count (open asks), not an operation; `open` became an operation verb with open_session_view (#706)",
	"open_points":            "a field of the plan card (open points), not an operation; `open` became an operation verb with open_session_view (#706)",
	"open_link":              "a web action id (open a link), not an operation; `open` became an operation verb with open_session_view (#706)",
	"send_at":                "a request field (send later, #309), not an operation; `send` became an operation verb with send_scheduled_message_now",
	"cancel_reason":          "a field of an ask's cancellation, not an operation; `cancel` became an operation verb with cancel_scheduled_message (#309)",
	"cancel_open_asks":       "the choice a close makes about the asks still open (cancel them), not an operation; `cancel` became an operation verb with cancel_scheduled_message (#309)",
	"ask_context_incomplete": "an error code (an agent's ask without its context, #609), not an operation; `ask` became an operation verb with ask_agent_about (#444)",
	"ask_owner":              "the wake policy's outcome (ask the owner), not an operation; `ask` became an operation verb with ask_agent_about (#444)",
	"ask_already_answered":   "an error code of answer_ask, not an operation; `ask` became an operation verb with ask_agent_about (#444)",
	"ask_question_locked":    "an error code of editing an ask's question, not an operation; `ask` became an operation verb with ask_agent_about (#444)",
}

// operationFiles: files that may name operations that don't exist (yet, or any more), keyed by path.
var operationFiles = map[string]string{
	"docs/design/diff-view.md":                                  "a proposal, nothing is built (its own status line): it names the operations it would add",
	"docs/design/onboarding.md":                                 "a proposal: it lists the operations it would add, 'names only, not designed here'",
	"docs/adr/0010-linear-automatic-reads-deliberate-writes.md": "its amendment records which operations were removed (get_agent, the task operations)",
	"docs/adr/0039-artifacts-blobs-and-sandboxed-html.md":       "an ADR is a record: it names the artifact operations before #786's server slice adds them",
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
// domain thing this", not "never write the word". Those are allowed by term, for every string. The glossary follows
// the UI words (owner decision, #438): the UI's own words are named in GLOSSARY.md as "UI word", not listed here.
var allowedTerms = map[string]string{
	"done":     "ordinary status word (a done item, Mark done); the Avoid is for a thread's state",
	"finished": "ordinary English in a sentence about a run",
	"deleted":  "ordinary English for a removed message",
	"item":     "ordinary English (list item, inbox item)",
	"app":      "ordinary English for the web app",
	"run":      "ordinary English verb",
	"request":  "ordinary English, and part of the name 'pull request'",
	"link":     "ordinary English, and the card kind 'link'",
	"issue":    "the tracker's issue, a card kind (a Reference), not a hub work item",
	"ai":       "the product name 'AI Hub'",
	"account":  "the Google account you sign in with, not a hub entity",
	"job":      "ordinary English for a piece of work",
	"block":    "ordinary English ('code block')",
	"action":   "ordinary English; Action is also a UI concept",
	"comment":  "a Reference kind (a GitHub comment)",
	"watch":    "ordinary English verb on a button",
	"notes":    "sample text ('Release notes')",
	"context":  "an Ask carries its context (GLOSSARY Ask, #609); the Avoid is for what an Agent remembers (Agent memory)",
	"model":    "the LLM model a harness runs; the glossary Avoid is for the Harness term",
}

var avoidAllowed = map[string]string{
	"prompt|extensions.form.showPrompt": "a hub command's prompt (GLOSSARY Command: a Prompt command is Markdown an agent executes, #738); the Avoid is for an Ask",
	"prompt|hubCommands.showPrompt":     "a hub command's prompt (GLOSSARY Command: a Prompt command is Markdown an agent executes, #738); the Avoid is for an Ask",
}
