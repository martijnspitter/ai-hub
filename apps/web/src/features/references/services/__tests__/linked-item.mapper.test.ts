import { describe, expect, it } from "vitest";
import type { LinkedItemChanged, OverviewReference } from "../../types/reference.types";
import { withLinkedItemChange } from "../linked-item.mapper";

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
			},
		]);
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
