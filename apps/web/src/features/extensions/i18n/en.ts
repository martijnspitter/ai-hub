// English copy of the extensions feature (#668). Merged into the app bundle in app/i18n.ts.
export const en = {
	"actions.extensions.run": "Run a command from an extension",
	"extensions.view.arguments": "Command",

	"extensions.needsThread.title": "A command runs in a thread",
	"extensions.needsThread.hint": "Open a thread, or start one, then run it from there.",

	"extensions.form.run": "Run",
	"extensions.form.requiredMark": "required",
	"extensions.form.choose": "Choose…",
	"extensions.form.none": "None",
	"extensions.form.required": "{name} is required.",
	"extensions.form.integer": "{name} must be a whole number.",
	"extensions.form.choice": "Pick one of the options for {name}.",
	"extensions.form.needsThread":
		"A command runs in a thread, and none is open. Open a thread, then run it from there.",
	"extensions.form.gone": "This command is no longer there",
	"extensions.form.showPrompt": "Show prompt",
	"extensions.form.promptNote":
		"What your agent will follow, as the hub holds it. The thread and your arguments are filled in when it runs.",
	"extensions.form.reference":
		"Pick one of the thread's for {name}, or write it as owner/repo#12, #12 or its URL.",
	"extensions.form.references.list": "{name} from this thread",
	"extensions.form.references.loading": "Reading the thread's pull requests and issues…",
	"extensions.form.references.none":
		"This thread references no pull request or issue yet. Type one below: owner/repo#12, #12 or its URL.",
	"extensions.form.references.nonePullRequest":
		"This thread references no pull request yet. Type one below: owner/repo#12, #12 or its URL.",
	"extensions.form.references.noneIssue":
		"This thread references no issue yet. Type one below: owner/repo#12, #12 or its URL.",
	"extensions.form.references.typed": "Or type one",
	"extensions.form.references.placeholder": "owner/repo#12, #12 or a URL",

	"extensions.agent.mine": "your agent",
	"extensions.agent.other": "an agent",
	"extensions.invocation.list": "Commands in this thread",
	"extensions.invocation.queued": "{command} is queued for {agent}.",
	"extensions.invocation.waiting": "{command} is waiting for {agent}'s runner.",
	"extensions.invocation.running": "{command} is running with {agent}.",
	"extensions.invocation.done": "{command} is done.",
	"extensions.invocation.doneNote": "The answer is the reply in this thread.",
	"extensions.invocation.failed": "{command} failed.",
} as const;
