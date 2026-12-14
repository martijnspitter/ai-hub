import { describe, expect, it } from "vitest";
import type { OverviewReference } from "../../types/reference.types";
import { referenceRow, referenceTag, toReferenceStates } from "../reference.mapper";

const ref: OverviewReference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 12,
	url: "https://github.com/acme/web-app/pull/12",
	label: "acme/web-app#12",
	title: "Retry migration",
	state: "merged",
	source: null,
	author: null,
	reviewers: [],
	withheld: [],
	linkedBy: null,
	provider: null,
	status: null,
	assignee: null,
	priority: null,
	ci: null,
};

describe("referenceRow", () => {
	it("names the title the card gave, links to the page, and keys the tag by repo and number", () => {
		expect(referenceRow(ref)).toMatchObject({
			label: "acme/web-app#12",
			title: "Retry migration",
			url: "https://github.com/acme/web-app/pull/12",
			itemKey: "acme/web-app#12",
		});
		expect(referenceRow(ref).tag.kindLabel).toBe("Pull request");
		expect(referenceRow({ ...ref, kind: "either", state: "unknown", title: null })).toMatchObject({
			tag: { kind: "either", kindLabel: "Pull request or issue", state: null },
			title: null,
		});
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

describe("toReferenceStates", () => {
	it("lists the tags of the items whose state the hub knows by repo and number, for the links in messages", () => {
		const unknown = { ...ref, repo: "Acme/Api", number: 7, state: "unknown" };
		expect(toReferenceStates([ref, unknown])).toEqual({
			"acme/web-app#12": {
				tag: {
					kind: "pull",
					kindLabel: "Pull request",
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
				kind: "pull",
				kindLabel: "Pull request",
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
				kind: "issue",
				kindLabel: "Issue",
				state: words,
				ci: null,
			});
		},
	);

	it.each([
		["open", "Todo", "accent", "issue"],
		["open", "In progress", "accent", "issue"],
		["closed", "Done", "neutral", "done"],
		["closed", "Canceled", "neutral", "done"],
		["open", null, "accent", "issue"],
	])("draws a %s Linear issue (%s) as a rail like a GitHub issue", (state, status, tone, icon) => {
		const tag = referenceTag({
			...ref,
			kind: "issue",
			provider: "linear",
			state,
			status,
			ci: ci("failed", 1, 1, 1),
		});
		expect(tag).toEqual({
			kind: "issue",
			kindLabel: "Linear issue",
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
