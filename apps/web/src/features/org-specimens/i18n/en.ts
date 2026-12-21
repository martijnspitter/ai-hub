// English copy of the workshop's specimens of Settings → Hub → Org (ADR-0035). Merged into the app bundle in app/i18n.ts.
export const en = {
	"org.specimens.title": "Org settings",
	"org.specimens.description":
		"The form of Settings → Hub → Org (ADR-0035): the name and the two lists of who may join, each with where it comes from. Named with its lists, people who no longer match, the lists set by the server's environment, an Org with no name and no list, a value typed wrong with the hub's refusal, and a phone's width. Sample data; the controls do nothing.",
	"org.specimens.named": "Named, with its lists",
	"org.specimens.unmatched": "People who no longer match the list",
	"org.specimens.locked":
		"The lists are set by the server's environment: read-only, the name still changes",
	"org.specimens.open": "No name and no list yet",
	"org.specimens.refused": "A wrong value at the field, and the hub's refusal with its hint",
	"org.specimens.phone": "On a phone",
	"org.specimens.refusedHint": "Add your own email address (or its domain) first.",
} as const;
