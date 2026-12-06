import { describe, expect, it } from "vitest";
import type { InboxRecord } from "../../types/inbox.types";
import type { InboxItemViewModel } from "../../types/inbox-item.types";
import { toAskSelection, toInboxItemViewModel, toItemSelection } from "../inbox.mapper";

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
		pending: null,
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

describe("a confused item (#359)", () => {
	const bob = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" } as const;
	const record = (
		reactions: readonly { emoji: string; actors: (typeof bob)[] }[],
	): InboxRecord => ({
		channelName: "dev",
		item: {
			id: "inb_1",
			kind: "confused",
			state: "pending",
			messageId: "msg_1",
			threadId: "msg_1",
			spaceId: "spc_dev",
			createdAt: "2026-12-01T10:00:00Z",
			ask: null,
			message: {
				id: "msg_1",
				threadId: "msg_1",
				channelId: "spc_dev",
				author: {
					type: "agent",
					id: "agt_anna",
					handle: "anna/agent",
					display_name: "Anna's agent",
				},
				body: "Done.",
				via: null,
				createdAt: "2026-12-01T10:00:00Z",
				version: 1,
				reactions,
			},
		},
	});

	it("says who is confused by your agent's message", () => {
		expect(toInboxItemViewModel(record([{ emoji: "❓", actors: [bob] }]), null).why).toBe(
			"Bob is confused by your agent's message",
		);
	});

	it("says someone when the message doesn't say who", () => {
		expect(toInboxItemViewModel(record([]), null).why).toBe(
			"Someone is confused by your agent's message",
		);
	});
});
