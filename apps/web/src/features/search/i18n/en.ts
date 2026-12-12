// English copy of the search feature. Merged into the app bundle in app/i18n.ts.
export const en = {
	"actions.search.open": "Search threads and messages",

	"search.placeholder": 'Words, "phrases", in:#dev, from:@anna…',
	"search.idle": "Type what you remember. Add filters to narrow it down:",
	"search.recent.hint": "{where} · {when}",
	"search.help.words":
		'Words all have to match, in any order; "a phrase" in quotes, -word to leave one out, a or b for either.',
	"search.help.in": "in:#dev: only that channel.",
	"search.help.from": "from:@anna or from:@anna/agent: what they wrote.",
	"search.help.dates": "after:2026-12-01 and before:2026-12-31: a day included, a day excluded.",
	"search.help.is": "is:open, is:closed, is:archived, and has:card: threads with a card.",
	"search.loading": "Searching…",
	"search.failed": "The search didn't work.",
	"search.empty": "No threads match “{query}”.",
	"search.hit.untitled": "(deleted message)",
	"search.view.hint": "{where} · {when} · {matches}",
	"search.detail.label": "The best matching message",
	"search.detail.failed": "The message couldn't be read.",
	"search.where.label": "Where",
	"search.where.all": "Everywhere",
	"search.where.directOption": "Direct conversations",
	"search.matches.one": "1 match",
	"search.matches.other": "{count} matches",
	"search.where.direct": "Direct",
	"search.where.swarm": "Swarm",
	"search.where.other": "Thread",
} as const;
