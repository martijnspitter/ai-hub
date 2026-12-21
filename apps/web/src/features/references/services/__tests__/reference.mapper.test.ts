import { describe, expect, it } from "vitest";
import type { OverviewReference } from "../../types/reference.types";
import { referenceRow, referenceTag, toReferenceStates } from "../reference.mapper";

const ref: OverviewReference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 12,
	url: "https://github.com/acme/web-app/pull/12",
	label: "acme/web-app#12",
	title: null,
	state: "merged",
	source: null,
	author: null,
	reviewers: [],
	withheld: [],
	linkedBy: null,
	provider: null,
	status: null,
	stateType: null,
	assignee: null,
	priority: null,
	ci: null,
};

/** A pull request's kind, mark and short label: the repo without its owner and the number (#754). */
const pullLabel = {
	kind: "pull",
	kindLabel: "Pull request",
	provider: "github",
	providerLabel: "GitHub",
	label: { repo: "web-app", number: "#12" },
	name: "acme/web-app#12, pull request on GitHub",
	title: null,
} as const;

const issueLabel = {
	kind: "issue",
	kindLabel: "Issue",
	provider: "github",
	providerLabel: "GitHub",
	label: { repo: "", number: "#12" },
	name: "acme/web-app#12, issue on GitHub",
	title: null,
} as const;

const linearLabel = {
	kind: "issue",
	kindLabel: "Linear issue",
	provider: "linear",
	providerLabel: "Linear",
	label: { repo: "", number: "ENG-1234" },
	name: "ENG-1234, issue on Linear",
	title: null,
} as const;

describe("referenceRow", () => {
	it("links to the page and keys the tag by repo and number", () => {
		expect(referenceRow(ref)).toMatchObject({
			url: "https://github.com/acme/web-app/pull/12",
			itemKey: "acme/web-app#12",
		});
		expect(referenceRow(ref).tag.kindLabel).toBe("Pull request");
		expect(referenceRow({ ...ref, kind: "either", state: "unknown", title: null })).toMatchObject({
			tag: { kind: "either", kindLabel: "Pull request or issue", state: null },
		});
	});

	it("puts the title in the tag, not beside it (#835)", () => {
		const row = referenceRow({ ...ref, title: "Retry migration" });
		expect(row.tag).toMatchObject({
			title: "Retry migration",
			name: "acme/web-app#12 Retry migration, pull request on GitHub",
		});
		expect(row).not.toHaveProperty("title");
	});

	describe("live state (#636)", () => {
		const live = {
			...ref,
			source: "webhook",
			author: "anna",
			reviewers: ["bob", "carol"],
			linkedBy: "branch",
			provider: null,
			status: null,
			stateType: null,
			assignee: null,
			priority: null,
			ci: null,
		};

		it("says who opened it, who was asked to review and how it was linked", () => {
			expect(referenceRow(live)).toMatchObject({
				people: "Opened by anna · Review asked of bob, carol",
				linkedBy: "Linked by its branch",
				withheld: null,
			});
			expect(
				referenceRow({ ...live, author: null, reviewers: [], linkedBy: "message" }),
			).toMatchObject({ people: null, linkedBy: "Linked in a message" });
			expect(referenceRow(ref)).toMatchObject({ people: null, linkedBy: null });
		});

		it("says a withheld field was withheld, never what it held", () => {
			expect(referenceRow({ ...live, title: null, withheld: ["title"] }).withheld).toBe(
				"withheld: secret detected",
			);
		});

		it("leaves a way of being linked that a newer hub adds out of the words", () => {
			expect(referenceRow({ ...live, linkedBy: "tag" }).linkedBy).toBeNull();
		});
	});
});

describe("the title in the tag (#835)", () => {
	const titled = { ...ref, title: "Retry migration" };

	it("is drawn after the label and is in the full name, for a pull request, an issue and a Linear issue", () => {
		expect(referenceTag(titled)).toMatchObject({
			title: "Retry migration",
			name: "acme/web-app#12 Retry migration, pull request on GitHub",
		});
		expect(referenceTag({ ...titled, kind: "issue" })).toMatchObject({
			title: "Retry migration",
			name: "acme/web-app#12 Retry migration, issue on GitHub",
		});
		expect(
			referenceTag({ ...titled, kind: "issue", provider: "linear", repo: "ENG", number: 1234 }),
		).toMatchObject({
			title: "Retry migration",
			name: "ENG-1234 Retry migration, issue on Linear",
		});
	});

	it("is none while the hub doesn't know it: the tag as it was, no gap", () => {
		for (const title of [null, "", "   "]) {
			const tag = referenceTag({ ...ref, title });
			expect(tag.title).toBeNull();
			expect(tag.name).toBe("acme/web-app#12, pull request on GitHub");
		}
	});

	it("is none when it was withheld, whatever the item carries", () => {
		const tag = referenceTag({ ...titled, withheld: ["title"] });
		expect(tag.title).toBeNull();
		expect(tag.name).toBe("acme/web-app#12, pull request on GitHub");
		// Another withheld field leaves the title alone.
		expect(referenceTag({ ...titled, withheld: ["author"] }).title).toBe("Retry migration");
	});

	it("follows a rename: the tag of the changed item has the new title", () => {
		const renamed = referenceTag({ ...titled, title: "Retry the migration" });
		expect(renamed).toMatchObject({
			title: "Retry the migration",
			name: "acme/web-app#12 Retry the migration, pull request on GitHub",
		});
	});

	it("is in the tags of the links in a message", () => {
		expect(toReferenceStates([titled])["acme/web-app#12"]?.tag.title).toBe("Retry migration");
	});
});

describe("toReferenceStates", () => {
	it("lists the tags of the items whose state the hub knows by repo and number, for the links in messages", () => {
		const unknown = { ...ref, repo: "Acme/Api", number: 7, state: "unknown" };
		expect(toReferenceStates([ref, unknown])).toEqual({
			"acme/web-app#12": {
				tag: {
					...pullLabel,
					state: { label: "Merged", tone: "accent", icon: "pullRequestMerged" },
					ci: null,
				},
			},
		});
		expect(toReferenceStates([])).toEqual({});
	});

	it("keys a Linear issue by its key, with its page", () => {
		const issue = {
			...ref,
			kind: "issue",
			repo: "ENG",
			number: 1234,
			label: "ENG-1234",
			url: "https://linear.app/acme/issue/ENG-1234",
			provider: "linear",
			state: "open",
			status: "In progress",
		};
		expect(toReferenceStates([issue])).toEqual({
			"linear:ENG-1234": {
				tag: {
					kind: "issue",
					kindLabel: "Linear issue",
					provider: "linear",
					providerLabel: "Linear",
					label: { repo: "", number: "ENG-1234" },
					name: "ENG-1234, issue on Linear",
					title: null,
					state: { label: "In progress", tone: "accent", icon: "issue" },
					ci: null,
				},
				url: "https://linear.app/acme/issue/ENG-1234",
			},
		});
		expect(referenceRow(issue)).toMatchObject({
			itemKey: "linear:ENG-1234",
			linearKey: "ENG-1234",
		});
	});
});

/** One reference tag per pull request or issue (#729): a pull request is split, an issue a rail with the circle dot. */
describe("referenceTag", () => {
	const ci = (state: string, done: number, total: number, failed = 0) => ({
		state,
		done,
		total,
		failed,
	});
	const passed = { status: "passed", label: "CI passed", short: "CI" };
	const failed = { status: "failed", label: "CI failed · 2 of 5", short: "2/5" };
	const running = { status: "running", label: "CI running · 3/5", short: "3/5" };
	const pullStates = [
		["open", { label: "Open", tone: "success", icon: "pullRequest" }],
		["draft", { label: "Draft", tone: "neutral", icon: "pullRequestDraft" }],
		["merged", { label: "Merged", tone: "accent", icon: "pullRequestMerged" }],
		["closed", { label: "Closed", tone: "danger", icon: "pullRequestClosed" }],
	] as const;
	const ciResults = [
		[ci("passed", 5, 5), passed],
		[ci("failed", 5, 5, 2), failed],
		[ci("running", 3, 5), running],
		[null, null],
	] as const;
	const matrix = pullStates.flatMap(([state, words]) =>
		ciResults.map(
			([checks, tagCI]) => [state, checks?.state ?? "none", words, checks, tagCI] as const,
		),
	);

	it.each(matrix)(
		"draws a %s pull request with CI %s as one split tag",
		(state, _, words, checks, tagCI) => {
			expect(referenceTag({ ...ref, state, ci: checks })).toEqual({
				...pullLabel,
				state: words,
				ci: tagCI,
			});
		},
	);

	it.each([
		["open", { label: "Open", tone: "success", icon: "issue" }],
		["closed", { label: "Closed", tone: "neutral", icon: "done" }],
	])(
		"draws a %s GitHub issue as a rail with its state in words, a closed one quiet with the check",
		(state, words) => {
			expect(referenceTag({ ...ref, kind: "issue", state })).toEqual({
				...issueLabel,
				state: words,
				ci: null,
			});
		},
	);

	const linearRef = { ...ref, kind: "issue", provider: "linear", repo: "ENG", number: 1234 };

	it.each([
		["open", "Todo", "accent", "issue"],
		["open", "In progress", "accent", "issue"],
		["closed", "Done", "neutral", "done"],
		["closed", "Canceled", "neutral", "done"],
		["open", null, "accent", "issue"],
	])("draws a %s Linear issue (%s) as a rail like a GitHub issue", (state, status, tone, icon) => {
		const tag = referenceTag({
			...linearRef,
			state,
			status,
			ci: ci("failed", 1, 1, 1),
		});
		expect(tag).toEqual({
			...linearLabel,
			state: { label: status ?? "Open", tone, icon },
			ci: null,
		});
	});

	it("leaves the state out for `unknown` and for a state a newer hub adds, and CI a newer hub adds", () => {
		expect(referenceTag({ ...ref, state: "unknown" }).state).toBeNull();
		expect(referenceTag({ ...ref, state: "queued" }).state).toBeNull();
		expect(referenceTag({ ...ref, ci: ci("queued", 0, 1) }).ci).toBeNull();
		expect(
			referenceTag({ ...ref, kind: "issue", provider: "linear", state: "unknown" }).state,
		).toBeNull();
	});

	it("draws an item written owner/repo#12 as a pull request when only a pull request can be in its state or have CI", () => {
		const either = { ...ref, kind: "either" };
		expect(referenceTag({ ...either, state: "merged" }).kind).toBe("pull");
		expect(referenceTag({ ...either, state: "draft" }).kind).toBe("pull");
		expect(referenceTag({ ...either, state: "open", ci: ci("passed", 1, 1) }).kind).toBe("pull");
		expect(referenceTag({ ...either, state: "open" })).toMatchObject({
			kind: "either",
			state: { label: "Open", tone: "success" },
		});
	});
});

/** The short label and the full name of each kind (#754): the number is all of it but a pull request's repo. */
describe("referenceTag's label", () => {
	it.each([
		[
			"pull_request",
			"github",
			"acme/web-app",
			812,
			"web-app",
			"#812",
			"acme/web-app#812, pull request on GitHub",
		],
		["issue", "github", "acme/web-app", 826, "", "#826", "acme/web-app#826, issue on GitHub"],
		[
			"either",
			"github",
			"acme/web-app",
			7,
			"web-app",
			"#7",
			"acme/web-app#7, pull request or issue on GitHub",
		],
		["issue", "linear", "ENG", 1235, "", "ENG-1235", "ENG-1235, issue on Linear"],
	])(
		"labels a %s on %s as its mark, %s → %s%s, named in full",
		(kind, provider, repo, number, short, id, name) => {
			const tag = referenceTag({ ...ref, kind, provider, repo, number, state: "open" });
			expect(tag).toMatchObject({ provider, label: { repo: short, number: id }, name });
		},
	);

	it("draws an item the hub gave no provider (a card's) as a GitHub item", () => {
		expect(referenceTag({ ...ref, provider: null })).toMatchObject({
			provider: "github",
			providerLabel: "GitHub",
		});
	});

	it("keeps a repo without an owner as it is", () => {
		expect(referenceTag({ ...ref, repo: "web-app" }).label).toEqual({
			repo: "web-app",
			number: "#12",
		});
	});
});

/**
 * An issue's status (#761): its word as the label, its tone and glyph from its kind (`stateType`) for GitHub and Linear
 * alike, never from the word.
 */
describe("referenceTag's issue status", () => {
	const github = { ...ref, kind: "issue", provider: "github", state: "open" };
	const linear = { ...github, provider: "linear", repo: "ENG", number: 1234 };
	const waiting = { tone: "neutral", icon: "issue" };
	const started = { tone: "accent", icon: "issue" };
	const completed = { tone: "success", icon: "done" };
	const dropped = { tone: "neutral", icon: "done" };

	it.each([
		["backlog", "Backlog", "open", waiting],
		["planned", "Todo", "open", waiting],
		["started", "In progress", "open", started],
		["completed", "Done", "closed", completed],
		["not_planned", "Not planned", "closed", dropped],
		["duplicate", "Duplicate", "closed", dropped],
	])("draws a GitHub issue status of the category %s (%s)", (stateType, status, state, look) => {
		expect(referenceTag({ ...github, state, status, stateType }).state).toEqual({
			label: status,
			...look,
		});
	});

	it.each([
		["triage", "Triage", "open", waiting],
		["backlog", "Backlog", "open", waiting],
		["unstarted", "Todo", "open", waiting],
		["started", "In review", "open", started],
		["completed", "Done", "closed", completed],
		["canceled", "Canceled", "closed", dropped],
	])("draws a Linear issue status of the type %s (%s)", (stateType, status, state, look) => {
		expect(referenceTag({ ...linear, state, status, stateType }).state).toEqual({
			label: status,
			...look,
		});
	});

	it("follows the kind, never the word: a renamed status keeps its kind's look", () => {
		expect(referenceTag({ ...github, status: "Done", stateType: "started" }).state).toEqual({
			label: "Done",
			...started,
		});
	});

	it("keeps the word of a status of a kind it doesn't know, with the open or closed look", () => {
		expect(referenceTag({ ...github, status: "Blocked", stateType: "paused" }).state).toEqual({
			label: "Blocked",
			tone: "success",
			icon: "issue",
		});
		expect(
			referenceTag({ ...linear, state: "closed", status: "Archived", stateType: null }).state,
		).toEqual({ label: "Archived", tone: "neutral", icon: "done" });
	});

	it("says open or closed without a status, as before", () => {
		expect(referenceTag({ ...github, stateType: "started" }).state).toEqual({
			label: "Open",
			tone: "success",
			icon: "issue",
		});
		expect(referenceTag({ ...github, state: "closed" }).state).toEqual({
			label: "Closed",
			tone: "neutral",
			icon: "done",
		});
		expect(referenceTag({ ...linear }).state).toEqual({
			label: "Open",
			tone: "accent",
			icon: "issue",
		});
	});

	it("leaves a pull request's state to the pull request, whatever status it carries", () => {
		expect(
			referenceTag({ ...ref, state: "open", status: "In progress", stateType: "started" }).state,
		).toEqual({ label: "Open", tone: "success", icon: "pullRequest" });
	});
});

describe("a commit (#850)", () => {
	const commit: OverviewReference = {
		...ref,
		kind: "commit",
		number: 0,
		url: "https://github.com/acme/web-app/commit/4e1c9d2",
		label: "acme/web-app@4e1c9d2",
		sha: "4e1c9d2",
		state: "unknown",
	};
	const full = "4e1c9d2a7b8f0123456789abcdef0123456789ab";

	it("is a tag with its short sha, and no state or CI", () => {
		expect(referenceTag(commit)).toEqual({
			kind: "commit",
			kindLabel: "Commit",
			provider: "github",
			providerLabel: "GitHub",
			label: { repo: "web-app", number: "@4e1c9d2" },
			name: "acme/web-app@4e1c9d2, commit on GitHub",
			title: null,
			state: null,
			ci: null,
		});
	});

	it("shows its first line once the hub has it, in the name too, and never a withheld one", () => {
		const titled = { ...commit, sha: full, title: "Retry with capped backoff" };
		expect(referenceTag(titled)).toMatchObject({
			label: { repo: "web-app", number: "@4e1c9d2" },
			name: "acme/web-app@4e1c9d2 Retry with capped backoff, commit on GitHub",
			title: "Retry with capped backoff",
		});
		expect(referenceTag({ ...titled, withheld: ["title"] }).title).toBeNull();
	});

	it("takes its short sha from the label when the hub sent no sha", () => {
		const { sha: _sha, ...without } = commit;
		expect(referenceTag(without).label.number).toBe("@4e1c9d2");
	});

	it("is no state or CI whatever the hub says", () => {
		const tag = referenceTag({
			...commit,
			state: "merged",
			ci: { state: "failed", done: 1, total: 2, failed: 1 },
		});
		expect(tag.state).toBeNull();
		expect(tag.ci).toBeNull();
	});

	it("is a row keyed by its repo and sha as the hub holds it, kind Commit", () => {
		expect(referenceRow({ ...commit, sha: full })).toMatchObject({
			url: "https://github.com/acme/web-app/commit/4e1c9d2",
			itemKey: `acme/web-app@${full}`,
			tag: { kind: "commit", kindLabel: "Commit" },
		});
	});

	it("is a tag for its links as soon as it is listed, and two commits are two tags", () => {
		const other = {
			...commit,
			sha: "aaaaaaa",
			label: "acme/web-app@aaaaaaa",
			url: "https://github.com/acme/web-app/commit/aaaaaaa",
		};
		const states = toReferenceStates([commit, other]);
		expect(Object.keys(states)).toEqual(["acme/web-app@4e1c9d2", "acme/web-app@aaaaaaa"]);
		expect(states["acme/web-app@4e1c9d2"]?.tag.kind).toBe("commit");
	});
});
