import { describe, expect, it } from "vitest";
import type { InboxItemViewModel } from "../../types/inbox-item.types";
import { toAskSelection, toItemSelection } from "../inbox.mapper";

const item = (answers: { answer: string; confirm: boolean }[] | null): InboxItemViewModel => ({
	id: "inb_1",
	why: "",
	author: "",
	where: "",
	time: "",
	body: "",
	target: { kind: "channel", channel: "dev", threadId: "msg_1" },
	path: "/channels/dev/threads/msg_1",
	ask: answers && {
		id: "ask_1",
		answers: answers.map((a) => ({ ...a, label: a.answer, variant: "primary" as const })),
		textHint: null,
		confirming: null,
	},
});

describe("toAskSelection", () => {
	it("names the item, the ask and the scope, and which of approve and deny are options", () => {
		expect(
			toAskSelection(
				item([
					{ answer: "approve", confirm: false },
					{ answer: "deny", confirm: false },
				]),
				"s1",
			),
		).toEqual({ itemId: "inb_1", askId: "ask_1", scope: "s1", approve: "answer", deny: "answer" });
	});

	it("says when approving must be confirmed first", () => {
		expect(toAskSelection(item([{ answer: "approve", confirm: true }]), "s1")).toEqual({
			itemId: "inb_1",
			askId: "ask_1",
			scope: "s1",
			approve: "confirm",
		});
	});

	it("offers neither on a choice and is empty without an ask", () => {
		expect(toAskSelection(item([{ answer: "blue", confirm: false }]), "s1")).toEqual({
			itemId: "inb_1",
			askId: "ask_1",
			scope: "s1",
		});
		expect(toAskSelection(item(null), "s1")).toEqual({});
	});
});

describe("toItemSelection", () => {
	it("names the item and where opening it goes", () => {
		expect(toItemSelection(item(null))).toEqual({
			itemId: "inb_1",
			path: "/channels/dev/threads/msg_1",
		});
	});
});
