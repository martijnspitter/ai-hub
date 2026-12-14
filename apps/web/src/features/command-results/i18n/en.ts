// Copy of the command result card (#752, ADR-0038 amendment 2). The `commandResult.sample.*` keys are the workshop's
// specimens: what an agent would write, kept here because no copy is hardcoded (ADR-0019).
export const en = {
	"commandResult.label": "Result of {command}",
	"commandResult.sections": "Sections of the result",
	"commandResult.state.queued": "Queued",
	"commandResult.state.running": "Running",
	"commandResult.state.done": "Done",
	"commandResult.state.failed": "Failed",
	"commandResult.state.superseded": "Superseded",
	"commandResult.empty.waiting": "Waiting for the agent",
	"commandResult.empty.nothing": "Nothing",
	"commandResult.action.runAgain": "Run again",
	"commandResult.action.copy": "Copy as Markdown",
	"commandResult.action.newer": "Show the newer run",
	"commandResult.severity.high": "High",
	"commandResult.severity.medium": "Medium",
	"commandResult.severity.low": "Low",
	"commandResult.diff.label": "Changes in {path}",
	"commandResult.findings.onLine": "Finding on line {line}",
	"commandResult.allChanges": "All changes ({count} files)",

	"commandResult.specimens.title": "Command result (#752)",
	"commandResult.specimens.description":
		"One card per command run: the frame the hub fills in, and the sections the command declares. Pick one layout for /standup and one for /review.",
	"commandResult.specimens.frames": "The frame in each state",
	"commandResult.specimens.standup": "/standup: two layouts",
	"commandResult.specimens.review": "/review: two layouts",
	"commandResult.variant.columns": "A · Columns",
	"commandResult.variant.columns.description":
		"Yesterday, Today and Needs you side by side; every row a reference tag. Reads at a glance on a wide screen; stacks on a phone.",
	"commandResult.variant.sections": "B · Stacked",
	"commandResult.variant.sections.description":
		"The three sections under each other, Needs you first, with their counts. Narrower and quicker to scan top to bottom.",
	"commandResult.variant.tabs": "A · Tabs",
	"commandResult.variant.tabs.description":
		"The verdict in the frame, then Overview, Diagrams, Changes and Findings as tabs. Each finding sits on its line in the diff.",
	"commandResult.variant.findings": "B · Findings first",
	"commandResult.variant.findings.description":
		"One page: the summary, then each finding with the diff lines it is about, then the diagrams before and after, with no tabs to click through.",

	"commandResult.sample.asked": "Asked by {person} · {agent} answered · {time}",
	"commandResult.sample.askedRunning": "Asked by {person} · {agent} · {time}",
	"commandResult.sample.person": "Anna",
	"commandResult.sample.agent": "Anna's agent",
	"commandResult.sample.standup.title": "Write my standup",
	"commandResult.sample.standup.headline":
		"Two pull requests merged; today the settings review and the CSV export.",
	"commandResult.sample.standup.yesterday": "Yesterday",
	"commandResult.sample.standup.today": "Today",
	"commandResult.sample.standup.needsYou": "Needs you",
	"commandResult.sample.standup.y1": "Merged the retry for flaky uploads",
	"commandResult.sample.standup.y2": "Fixed the reconnect loop in the event stream",
	"commandResult.sample.standup.y3": "Closed the duplicate sign-in report",
	"commandResult.sample.standup.t1": "Review Bob's settings page",
	"commandResult.sample.standup.t2": "Start the export to CSV",
	"commandResult.sample.standup.t3": "Answer Bob's question about the cache in #web",
	"commandResult.sample.standup.n1": "Approve the release of v0.4.0",
	"commandResult.sample.standup.n1Note": "An ask, since 09:12",
	"commandResult.sample.standup.n2": "CI is red: a flaky upload test",
	"commandResult.sample.review.title": "Review a pull request",
	"commandResult.sample.review.headline":
		"Solid retry logic; one race when two retries finish together, and the backoff has no test.",
	"commandResult.sample.review.outcome": "Ready after small fixes",
	"commandResult.sample.review.overview": "Overview",
	"commandResult.sample.review.diagrams": "Diagrams",
	"commandResult.sample.review.changes": "Changes",
	"commandResult.sample.review.findings": "Findings",
	"commandResult.sample.review.summary":
		"Uploads that fail with a network error are now retried up to three times with a growing delay, instead of failing at once. The queue keeps a retry count per upload and gives up with the last error.",
	"commandResult.sample.review.facts.files": "Files",
	"commandResult.sample.review.facts.lines": "Lines",
	"commandResult.sample.review.facts.tests": "Tests",
	"commandResult.sample.review.facts.testsValue": "2 added, backoff untested",
	"commandResult.sample.review.facts.risk": "Risk",
	"commandResult.sample.review.facts.riskValue": "Medium: the upload queue",
	"commandResult.sample.review.before": "Before: a failed upload fails at once.",
	"commandResult.sample.review.after": "After: up to three retries, the delay doubling.",
	"commandResult.sample.review.f1": "Two retries can finish together and both mark the upload done",
	"commandResult.sample.review.f1Note":
		"`finish` reads `attempts` before the await and writes after it. Check the state again after the await, or keep one promise per upload.",
	"commandResult.sample.review.f2": "The backoff has no test",
	"commandResult.sample.review.f2Note":
		"Nothing checks that the delay doubles or that it stops at three tries. A test with fake timers would catch a change to either.",
	"commandResult.sample.review.f3": "The 250 ms first delay is a bare number",
	"commandResult.sample.review.f3Note":
		"Name it next to `maxAttempts`, so both limits are in one place.",
	"commandResult.sample.failedReason":
		"gh isn't installed on Anna's runner, so the agent couldn't read the pull request.",
	"commandResult.sample.queuedNote": "Waiting for Anna's agent's runner",
} as const;
