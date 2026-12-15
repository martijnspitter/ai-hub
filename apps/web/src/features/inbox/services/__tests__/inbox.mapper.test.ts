import { describe, expect, it } from "vitest";
import type { InboxRecord } from "../../types/inbox.types";
import type { InboxItemViewModel } from "../../types/inbox-item.types";
import {
	toAskSelection,
	toInboxItemViewModel,
	toItemSelection,
	toPendingAnswerViewModel,
} from "../inbox.mapper";

const item = (answers: { answer: string; confirm: boolean }[] | null): InboxItemViewModel => ({
	id: "inb_1",
	why: "",
	author: "",
	where: "",
	time: "",
	body: "",
	reason: null,
	icon: null,
	openLabel: "",
	target: { kind: "channel", channel: "dev", threadId: "msg_1" },
	path: "/channels/dev/threads/msg_1",
	ask: answers && {
		id: "ask_1",
		answers: answers.map((a) => ({ ...a, label: a.answer, variant: "primary" as const })),
		pending: null,
		textHint: null,
		confirming: null,
		note: null,
		context: null,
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

describe("toAskSelection with a context (#621)", () => {
	it("tells `space` the ask has a context and whether it is open", () => {
		const base = item([{ answer: "approve", confirm: false }]);
		const withContext = (expanded: boolean): InboxItemViewModel => ({
			...base,
			ask: base.ask && {
				...base.ask,
				context: {
					askId: "ask_1",
					expanded,
					sheet: false,
					recommendation: null,
					context: "Why.",
					options: [],
					noCodeReason: null,
				},
			},
		});
		expect(toAskSelection(withContext(false), "s1")).toMatchObject({
			hasContext: "true",
			expanded: "false",
		});
		expect(toAskSelection(withContext(true), "s1")).toMatchObject({ expanded: "true" });
		expect(toAskSelection(base, "s1")).not.toHaveProperty("hasContext");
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
			scheduledId: "",
			scheduled: null,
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

describe("the note of an ask (#406)", () => {
	const askRecord = (kind: "text" | "choice" | "approve" | "wake"): InboxRecord => ({
		channelName: "dev",
		item: {
			id: "inb_1",
			kind: "ask",
			state: "pending",
			messageId: "msg_1",
			threadId: "msg_1",
			spaceId: "spc_dev",
			createdAt: "2026-12-01T10:00:00Z",
			message: null,
			scheduledId: "",
			scheduled: null,
			ask: {
				id: "ask_1",
				kind,
				state: "open",
				options: kind === "text" ? [] : ["approve", "deny"],
				messageId: "msg_1",
				irreversible: false,
				detail: null,
			},
		},
	});

	it("is offered on choice and approve asks, closed and empty at first", () => {
		for (const kind of ["choice", "approve"] as const) {
			expect(toInboxItemViewModel(askRecord(kind), null).ask?.note).toEqual({
				open: false,
				text: "",
				maxLength: 4000,
			});
		}
	});

	it("is not offered on text and wake asks", () => {
		for (const kind of ["text", "wake"] as const) {
			expect(toInboxItemViewModel(askRecord(kind), null).ask?.note).toBeNull();
		}
	});

	it("shows what is typed, and is gone once an answer is on its way", () => {
		const notes = { ask_1: { open: true, text: "Keep it a week." } };
		expect(toInboxItemViewModel(askRecord("approve"), null, {}, notes).ask?.note).toEqual({
			...notes.ask_1,
			maxLength: 4000,
		});
		expect(
			toInboxItemViewModel(askRecord("approve"), null, { ask_1: "approve" }, notes).ask?.note,
		).toBeNull();
	});

	it("the selection says `n` may open it only where there is a note and no confirmation", () => {
		const open = { ...item([{ answer: "approve", confirm: false }]) };
		const withNote = {
			...open,
			ask: open.ask && { ...open.ask, note: { open: false, text: "", maxLength: 4000 } },
		};
		expect(toAskSelection(withNote, "s1")).toMatchObject({ canNote: "true" });
		expect(toAskSelection(open, "s1")).not.toHaveProperty("canNote");
	});

	it("the selection carries the note typed so far, so `a` and `d` send it as the buttons do (#734)", () => {
		const open = item([{ answer: "approve", confirm: false }]);
		const typed = (text: string) => ({
			...open,
			ask: open.ask && { ...open.ask, note: { open: true, text, maxLength: 4000 } },
		});
		expect(toAskSelection(typed("Keep it a week."), "s1")).toMatchObject({
			note: "Keep it a week.",
		});
		expect(toAskSelection(typed(""), "s1")).not.toHaveProperty("note");
		expect(toAskSelection(open, "s1")).not.toHaveProperty("note");
	});
});

describe("the toast of an answer that can still be undone", () => {
	it("says the answer as on its button", () => {
		expect(toPendingAnswerViewModel("approve", false)).toBe("Answered: Approve");
		expect(toPendingAnswerViewModel("SQLite", false)).toBe("Answered: SQLite");
	});

	it("says a note goes with it, so a lost or wrong note can still be undone (#734)", () => {
		expect(toPendingAnswerViewModel("approve", true)).toBe("Answered: Approve, with a note");
		expect(toPendingAnswerViewModel("SQLite", true)).toBe("Answered: SQLite, with a note");
	});
});

describe("an item that says a scheduled message wasn't posted (#309)", () => {
	const record = (
		failureCode: string,
		kind: "new_thread" | "reply",
		channelName: string | null,
		body = "Checking on the PR, is CI green yet?",
		failureMessage = "",
	): InboxRecord => ({
		channelName,
		item: {
			id: "inb_1",
			kind: "scheduled_message_failed",
			state: "pending",
			messageId: "msg_new",
			threadId: "msg_root",
			spaceId: "spc_dev",
			createdAt: "2026-12-02T09:00:15Z",
			message: null,
			ask: null,
			scheduledId: "sch_1",
			scheduled: { id: "sch_1", kind, body, failureCode, failureMessage },
		},
	});

	it("says why, in plain words, where it was going and what it said, and opens the Scheduled list", () => {
		const vm = toInboxItemViewModel(record("thread_not_found", "reply", "dev"), null);
		expect(vm).toMatchObject({
			why: "Couldn't send your scheduled message",
			author: "",
			where: "Reply in #dev",
			body: "Checking on the PR, is CI green yet?",
			reason: "The thread isn't there any more, or you can no longer see it.",
			icon: "blocked",
			path: "/scheduled",
			openLabel: "Open scheduled messages",
			ask: null,
		});
		expect(toItemSelection(vm)).toEqual({ itemId: "inb_1", path: "/scheduled" });
	});

	it("has a reason for every failure code the hub records, and the hub's words for one it doesn't know", () => {
		const reason = (code: string, message = "") =>
			toInboxItemViewModel(record(code, "new_thread", null, "x", message), null).reason;
		for (const code of [
			"thread_not_found",
			"conversation_not_found",
			"channel_not_found",
			"scheduled_author_inactive",
			"agent_loop_limit",
			"agent_budget_exceeded",
			"secret_detected",
			"schedule_overdue",
		]) {
			expect(reason(code), code).not.toMatch(/couldn't be posted/);
		}
		expect(reason("schedule_overdue")).toContain("24 hours");
		expect(reason("something_new", "the hub said so")).toBe(
			"It couldn't be posted: the hub said so",
		);
		expect(reason("")).toBe("It couldn't be posted.");
	});

	it("names a new thread, a direct conversation, and shortens a long text", () => {
		const vm = toInboxItemViewModel(
			record("schedule_overdue", "new_thread", null, `${"a".repeat(300)}`),
			null,
		);
		expect(vm.where).toBe("New thread in Direct conversation");
		expect(vm.body).toHaveLength(200);
		expect(vm.body.endsWith("…")).toBe(true);
		expect(
			toInboxItemViewModel(record("schedule_overdue", "new_thread", null, ""), null).body,
		).toBe("");
	});
});
