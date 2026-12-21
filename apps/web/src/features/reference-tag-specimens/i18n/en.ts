// English copy of the workshop's reference tag specimens (#729). Merged into the app bundle in app/i18n.ts.
export const en = {
	"referenceTag.specimens": "Reference tag",
	"referenceTag.specimens.description":
		"A pull request is split: its GitHub or Linear mark and short label, its state, its CI. An issue, GitHub or Linear, is a rail: the circle dot (the check once done), a stripe in its status's colour, the mark and the number, and its status in words. Hover a label for its full name; where it doesn't fit, the repo is cut, never the number.",
	"referenceTag.specimens.states": "States",
	"referenceTag.specimens.titles": "Titles",
	"referenceTag.specimens.titles.description":
		"The item's title follows the label, on one line: cut with an ellipsis at a max width (24ch), and by the width the line has. It gives way first, then the repo, never the number, the state or CI. Its full text is the tooltip and in the accessible name. Without a title, or with one withheld because it held a secret, the tag is as it was.",
	"referenceTag.specimens.diff": "View diff",
	"referenceTag.specimens.diff.description":
		"Where the thread offers it, a pull request's tag ends in one more part: View diff, an icon with its name as the tooltip, which opens the pull request's diff in the panel. While the hub reads the pull request (the first open can take a few seconds) the part shows the running glyph. Issues have none. On a phone it is a 44px target.",
	"referenceTag.specimens.diff.phone": "View diff, on a phone's width",
	"referenceTag.specimens.diff.label": "View diff",
	"referenceTag.specimens.phone": "On a phone's width",
	"referenceTag.specimens.commits": "Commits",
	"referenceTag.specimens.commits.description":
		"A commit link is a split tag with no state and no CI: the mark, the repo and the short sha (web-app@4e1c9d2), then the commit's first line once the hub has opened its diff, cut at the same max width, whole in the tooltip and the accessible name. It ends in View diff, as a pull request's does, and shows no version switcher: a commit has one version.",
	"referenceTag.specimens.commits.phone": "Commits, on a phone's width",
	"referenceTag.specimens.commits.none": "No title yet: the short sha alone",
	"referenceTag.specimens.commits.short": "A short first line: all of it",
	"referenceTag.specimens.commits.long": "A long first line: cut at the max width",
	"referenceTag.specimens.commits.withheld": "A first line withheld (a secret): the tag as it was",
	"referenceTag.specimens.commits.longRepo":
		"A long repo and a long first line: the title goes first",
	"referenceTag.specimens.title.commit": "Cap the retry backoff",
	"referenceTag.specimens.title.commit.long":
		"Retry with a capped backoff and jitter so a slow network does not make every upload retry at once",
	"referenceTag.specimens.inMessage": "In a message",
	"referenceTag.specimens.inOverview": "In the Overview",
	"referenceTag.specimens.status.backlog": "Backlog",
	"referenceTag.specimens.status.planned": "Todo",
	"referenceTag.specimens.status.unstarted": "Todo",
	"referenceTag.specimens.status.started": "In progress",
	"referenceTag.specimens.status.completed": "Done",
	"referenceTag.specimens.status.not_planned": "Not planned",
	"referenceTag.specimens.status.duplicate": "Duplicate",
	"referenceTag.specimens.status.canceled": "Canceled",
	"referenceTag.specimens.longRepo": "Pull request · a long repo name",
	"referenceTag.specimens.title.pull": "Retry flaky uploads",
	"referenceTag.specimens.title.issue": "Slow uploads fail",
	"referenceTag.specimens.title.linear": "Roll out upload retries",
	"referenceTag.specimens.titles.long": "A long title: cut at the max width",
	"referenceTag.specimens.titles.short": "A short title: all of it",
	"referenceTag.specimens.titles.none": "No title (the hub doesn't know it): the tag as it was",
	"referenceTag.specimens.titles.withheld": "A title withheld (a secret): the tag as it was",
	"referenceTag.specimens.titles.longRepo": "A long repo and a long title: the title goes first",
	"referenceTag.specimens.title.pull.long":
		"Retry flaky uploads with a backoff that survives a slow network and resumes where it stopped",
	"referenceTag.specimens.title.issue.long":
		"Uploads fail on a slow network and the retry never fires again",
	"referenceTag.specimens.title.linear.long":
		"Roll out the upload retries to every region once the canary is green",
	"referenceTag.specimens.title.short": "Fix typo",
	"referenceTag.specimens.prose.before": "Fixed in ",
	"referenceTag.specimens.prose.middle": "; the rollout is ",
	"referenceTag.specimens.prose.and": " and ",
	"referenceTag.specimens.prose.after": " can close once it ships.",
} as const;
