import { describe, expect, it } from "vitest";
import type { OverviewReference } from "../../types/reference.types";
import { referenceRow, toReferenceStates } from "../reference.mapper";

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
	it.each([
		["open", "Open", "success"],
		["draft", "Draft", "neutral"],
		["merged", "Merged", "accent"],
		["closed", "Closed", "danger"],
	])("shows a %s item as %s", (state, label, tone) => {
		expect(referenceRow({ ...ref, state }).state).toEqual({ label, tone });
	});

	it("says the state is unknown, for `unknown` and for a state a newer hub adds", () => {
		expect(referenceRow({ ...ref, state: "unknown", title: null }).state.label).toBe(
			"State unknown",
		);
		expect(referenceRow({ ...ref, state: "queued" }).state).toEqual({
			label: "State unknown",
			tone: "neutral",
		});
	});

	it("names its kind, the title the card gave, and links to the page", () => {
		expect(referenceRow(ref)).toMatchObject({
			label: "acme/web-app#12",
			title: "Retry migration",
			kindLabel: "Pull request",
			url: "https://github.com/acme/web-app/pull/12",
		});
		expect(referenceRow({ ...ref, kind: "either", title: null })).toMatchObject({
			kindLabel: "Pull request or issue",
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
	it("lists the states the hub knows by repo and number, for the pills beside links", () => {
		const unknown = { ...ref, repo: "Acme/Api", number: 7, state: "unknown" };
		expect(toReferenceStates([ref, unknown])).toEqual({
			"acme/web-app#12": { label: "Merged", tone: "accent" },
		});
		expect(toReferenceStates([])).toEqual({});
	});
});

describe("CI badges (#646)", () => {
	const ci = (state: string, done: number, total: number, failed = 0) => ({
		...ref,
		ci: { state, done, total, failed },
	});

	it.each([
		[ci("passed", 5, 5), { label: "CI passed", tone: "success" }],
		[ci("failed", 5, 5, 2), { label: "CI failed · 2 of 5", tone: "danger" }],
		[ci("running", 3, 5), { label: "CI running · 3/5", tone: "warning" }],
	])("shows the checks of a pull request as a badge", (item, badge) => {
		expect(referenceRow(item).ci).toEqual(badge);
		expect(toReferenceStates([item])["acme/web-app#12"]?.ci).toEqual(badge);
	});

	it("shows none without checks, for a state a newer hub adds, and for a Linear issue", () => {
		expect(referenceRow(ref).ci).toBeNull();
		expect(referenceRow(ci("queued", 0, 1)).ci).toBeNull();
		expect(toReferenceStates([ref])["acme/web-app#12"]).not.toHaveProperty("ci");
		expect(referenceRow({ ...ci("failed", 1, 1, 1), provider: "linear" }).ci).toBeNull();
	});
});
