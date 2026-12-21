// English copy of the diffs specimens, shown in the workshop (#443). Merged into the app bundle in app/i18n.ts.
export const en = {
	"diffs.specimens.title": "Diff",
	"diffs.specimens.description":
		"A diff of a thread (ADR-0036): the file tree beside every file in one scroll, the panel beside a thread, collapsed files and a phone. Drawn from the live views, from the same JSON the hub serves.",
	"diffs.specimens.card": "The card in a thread",
	"diffs.specimens.tree": "Tree and stream: full width, one file viewed, one chosen",
	"diffs.specimens.panel":
		"In the panel beside a thread: unified, the tree folded into a file switcher",
	"diffs.specimens.collapsed":
		"Collapsed files: lock, generated, binary, large and excluded ones as notes with their counts",
	"diffs.specimens.github":
		"A pull request fetched from GitHub, posted by the hub: a file withheld by the secret guard, a large one with its link, the files not listed, and the newer version a push made",
	"diffs.specimens.phone": "On a phone: full page, unified, code scrolls sideways inside its block",
	"diffs.specimens.commentBox":
		"Commenting (#444): two lines picked, the box open under them with what was written",
	"diffs.specimens.inlineThread":
		"A thread under a line: the question and the agent's answer, and a comment made on v1 of the diff where the line is the same",
	"diffs.specimens.phoneComments":
		"On a phone: a thread under a line and the box open under another",
	"diffs.specimens.compare":
		"Comparing (#849): what the push changed since v1, with the picker, the way back to v2 in full and a line on comments",
	"diffs.specimens.compareProblem":
		"The hub can't compare: the versions came from a local range, so it hands over the command that sends the change by hand",
	"diffs.specimens.comparePhone": "On a phone: the comparison, and GitHub unreachable with a retry",
} as const;
