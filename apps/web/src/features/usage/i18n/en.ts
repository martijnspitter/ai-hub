// English copy of the usage feature. Merged into the app bundle in app/i18n.ts.
export const en = {
	"usage.loading": "Loading usage…",
	"usage.failed": "Couldn't load usage.",
	"usage.tokens": "{input} in · {output} out",
	"usage.tokens.none": "No usage reported",
	"usage.cache": "{read} cache read · {write} cache write",
	"usage.cost.none": "no cost reported",
	"usage.cost.partial": "{cost} + {count} without cost",
	"usage.turns.one": "1 turn",
	"usage.turns.other": "{count} turns",
	"usage.day.today": "Today",
	"usage.day.yesterday": "Yesterday",
	"usage.line.none": "No usage reported yet",
	"usage.summary.title": "Usage, last 7 days",
	"usage.agent.title": "Usage",
	"usage.agent.description":
		"What your agent's sessions used, as their harnesses reported it: tokens and cost, never content. Days are UTC.",
	"usage.agent.week": "Last 7 days",
	"usage.agent.empty":
		"No usage reported in the last 7 days. It shows here once your agent runs a turn.",
} as const;
