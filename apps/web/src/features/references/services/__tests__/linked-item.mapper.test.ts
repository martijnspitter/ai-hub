import { describe, expect, it } from "vitest";
import type { LinkedItemChanged, OverviewReference } from "../../types/reference.types";
import { withLinkedItemChange, withoutLinkedIssue } from "../linked-item.mapper";

const open: OverviewReference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 12,
	url: "https://github.com/acme/web-app/pull/12",
	label: "acme/web-app#12",
	title: "Retry migration",
	state: "open",
	source: "card",
	author: null,
	reviewers: [],
	withheld: [],
	linkedBy: "message",
	provider: null,
	status: null,
	stateType: null,
	assignee: null,
	priority: null,
	ci: null,
};

const changed = (over: Partial<LinkedItemChanged> = {}): LinkedItemChanged => ({
	thread_id: "msg_1",
	source: "github",
	repository: "Acme/Web-App",
	number: 12,
	kind: "pull_request",
	title: "Retry migration (v2)",
	state: "merged",
	previous_state: "open",
	change: "merged",
	url: "https://github.com/acme/web-app/pull/12",
	author: "anna",
	reviewers: ["bob"],
	withheld: [],
	...over,
});

describe("withLinkedItemChange", () => {
	it("moves the item it names, found whatever the case of its repo, and keeps how it was linked", () => {
		expect(withLinkedItemChange([open], changed())).toEqual([
			{
				...open,
				title: "Retry migration (v2)",
				state: "merged",
				source: "webhook",
				author: "anna",
				reviewers: ["bob"],
				provider: "github",
			},
		]);
	});

	describe("a Linear issue (#643)", () => {
		const issue: OverviewReference = {
			...open,
			kind: "issue",
			repo: "ENG",
			number: 1234,
			url: "https://linear.app/acme/issue/ENG-1234/fix",
			label: "ENG-1234",
			title: "Fix the login",
			state: "open",
			provider: "linear",
			status: "Todo",
			stateType: null,
			assignee: "anna",
			priority: "High",
			linkedBy: "link",
		};
		const linear = (over: Partial<LinkedItemChanged> = {}) =>
			changed({
				source: "linear",
				repository: "ENG",
				number: 1234,
				kind: "issue",
				title: "Fix the login",
				state: "open",
				previous_state: "Todo",
				change: "In progress",
				status: "In progress",
				stateType: null,
				assignee: "bob",
				priority: "Urgent",
				url: issue.url,
				author: "",
				reviewers: [],
				...over,
			});

		it("takes the new status, assignee and priority, and keeps how it was linked", () => {
			expect(withLinkedItemChange([issue], linear())).toEqual([
				{
					...issue,
					status: "In progress",
					stateType: null,
					assignee: "bob",
					priority: "Urgent",
					source: "webhook",
					reviewers: [],
				},
			]);
		});

		it("adds an issue the Overview doesn't have yet, labelled by its key", () => {
			expect(withLinkedItemChange([], linear())).toMatchObject([
				{ label: "ENG-1234", provider: "linear", status: "In progress", kind: "issue" },
			]);
		});

		it("is removed when it is unlinked, whatever the case of the key, and nothing else is", () => {
			expect(withoutLinkedIssue([open, issue], "eng-1234")).toEqual([open]);
			expect(withoutLinkedIssue([open], "ENG-1234")).toEqual([open]);
		});
	});

	it("leaves the other items as they are", () => {
		const other = { ...open, number: 3, label: "acme/web-app#3" };
		expect(withLinkedItemChange([open, other], changed()).at(1)).toBe(other);
	});

	it("shows a title that held a secret as none, and says it was withheld", () => {
		expect(
			withLinkedItemChange([open], changed({ title: "", withheld: ["title"] }))[0],
		).toMatchObject({
			title: null,
			withheld: ["title"],
		});
	});

	it("keeps the title it has when an event comes without one, and tolerates null lists", () => {
		expect(
			withLinkedItemChange([open], changed({ title: "", reviewers: null, withheld: null }))[0],
		).toMatchObject({ title: "Retry migration", reviewers: [], withheld: [] });
	});

	it("adds an item the Overview doesn't know yet", () => {
		const added = withLinkedItemChange(
			[open],
			changed({ number: 13, kind: "issue", state: "open" }),
		);
		expect(added).toHaveLength(2);
		expect(added[1]).toMatchObject({ kind: "issue", label: "Acme/Web-App#13", linkedBy: null });
	});
});

describe("CI in a linked item change (#646)", () => {
	it("takes the CI the event carries, and none when it carries none", () => {
		const [running] = withLinkedItemChange(
			[open],
			changed({ ci_state: "running", ci_done: 3, ci_total: 5, ci_failed: 0 }),
		);
		expect(running?.ci).toEqual({ state: "running", done: 3, total: 5, failed: 0 });
		const [passed] = withLinkedItemChange(
			[running ?? open],
			changed({ ci_state: "passed", ci_done: 5, ci_total: 5, ci_failed: 0 }),
		);
		expect(passed?.ci).toEqual({ state: "passed", done: 5, total: 5, failed: 0 });
		expect(withLinkedItemChange([passed ?? open], changed())[0]?.ci).toBeNull();
	});
});

describe("an issue's status in a linked item change (#761)", () => {
	it("takes a GitHub issue's status and its kind, and none when the event carries none", () => {
		const issue = { ...open, kind: "issue", state: "open" };
		const [moved] = withLinkedItemChange(
			[issue],
			changed({ kind: "issue", state: "open", status: "In review", state_type: "started" }),
		);
		expect(moved).toMatchObject({ status: "In review", stateType: "started" });
		const [plain] = withLinkedItemChange(
			[moved ?? issue],
			changed({ kind: "issue", state: "open" }),
		);
		expect(plain).toMatchObject({ status: null, stateType: null });
	});
});
