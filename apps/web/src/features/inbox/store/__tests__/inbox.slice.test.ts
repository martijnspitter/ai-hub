import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import type { InboxItem } from "../../types/inbox.types";
import {
	inboxItemCompleting,
	inboxLoaded,
	inboxReducer,
	inboxThreadReading,
	selectInboxAsk,
	selectInboxCount,
	selectInboxItemCountByThread,
	selectInboxItemIdsBySpace,
	selectInboxItems,
	selectOpenTextAsksByThread,
	selectScheduledNote,
} from "../inbox.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const bootstrap: HubBootstrap = {
	me: {
		user: { ...anna, email: "anna@acme.test", role: "admin", created_at: "2026-12-01T10:00:00Z" },
		agent: {
			id: "agt_anna",
			kind: "personal",
			handle: "anna/agent",
			display_name: "Anna's agent",
			created_at: "2026-12-01T10:00:00Z",
		},
		acting_as: anna,
	},
	channels: [],
	seq: 0,
	inbox_pending: 2,
	connected_services: [],
};

let seq = 0;
function event(type: string, payload: HubEvent["payload"], at = "2026-12-01T10:00:00Z"): HubEvent {
	seq++;
	return { seq, id: `evt_${seq}`, type, occurred_at: at, actor: anna, subject: "inbox", payload };
}
const created = (
	id: string,
	recipient = "usr_anna",
	space = "spc_dev",
	at = "2026-12-01T10:00:00Z",
) =>
	event(
		"inbox.item_created",
		{
			item_id: id,
			recipient_id: recipient,
			kind: "mention",
			message_id: `msg_${id}`,
			thread_id: `msg_${id}`,
			space_id: space,
		},
		at,
	);
const item = (id: string): InboxItem => ({
	id,
	kind: "dm",
	state: "pending",
	messageId: "msg_x",
	threadId: "msg_x",
	spaceId: "spc_dm",
	createdAt: "2026-12-01T09:00:00Z",
	message: null,
	ask: null,
	scheduledId: "",
	scheduled: null,
});
const root = (state: ReturnType<typeof inboxReducer>) => ({ inbox: state });

describe("inbox slice", () => {
	it("counts from bootstrap until list_inbox answers, then from the items", () => {
		let state = inboxReducer(undefined, bootstrapReceived(bootstrap));
		expect(selectInboxCount(root(state))).toBe(2);
		state = inboxReducer(state, eventsReceived([created("inb_new")]));
		expect(selectInboxCount(root(state))).toBe(3);
		state = inboxReducer(state, inboxLoaded([item("inb_1")]));
		expect(selectInboxCount(root(state))).toBe(1);
	});

	it("projects your inbox events only, newest first, and drops done and dismissed items", () => {
		let state = inboxReducer(undefined, bootstrapReceived(bootstrap));
		state = inboxReducer(state, inboxLoaded([item("inb_1")]));
		state = inboxReducer(
			state,
			eventsReceived([
				created("inb_2", "usr_anna", "spc_dev", "2026-12-01T10:00:00Z"),
				created("inb_agent", "agt_anna"),
				created("inb_3", "usr_anna", "spc_dev", "2026-12-01T10:05:00Z"),
				event("inbox.item_acked", { item_id: "inb_2", recipient_id: "usr_anna" }),
				event("inbox.item_dismissed", { item_id: "inb_1", recipient_id: "usr_anna" }),
			]),
		);

		expect(selectInboxItems(root(state)).map((it) => [it.id, it.state])).toEqual([
			["inb_3", "pending"],
			["inb_2", "acked"],
		]);
		expect(selectInboxItemIdsBySpace(root(state))).toEqual({ spc_dev: ["inb_3", "inb_2"] });
		expect(selectInboxItemCountByThread(root(state))).toEqual({ msg_inb_3: 1, msg_inb_2: 1 });

		state = inboxReducer(state, inboxItemCompleting("inb_3"));
		state = inboxReducer(
			state,
			eventsReceived([event("inbox.item_done", { item_id: "inb_2", recipient_id: "usr_anna" })]),
		);
		expect(selectInboxItems(root(state))).toEqual([]);
		expect(inboxReducer(state, signedOut()).recipientId).toBeNull();
	});

	it("marking a thread read removes its items at once, never an ask, never another thread's", () => {
		const item = (id: string, kind: InboxItem["kind"], threadId: string): InboxItem => ({
			id,
			kind,
			state: "pending",
			messageId: `msg_${id}`,
			threadId,
			spaceId: "spc_dev",
			createdAt: "2026-12-01T10:00:00Z",
			message: null,
			ask: null,
			scheduledId: "",
			scheduled: null,
		});
		let state = inboxReducer(undefined, bootstrapReceived(bootstrap));
		state = inboxReducer(
			state,
			inboxLoaded([
				item("inb_1", "mention", "msg_a"),
				item("inb_2", "reply", "msg_a"),
				item("inb_3", "dm", "msg_a"),
				item("inb_4", "ask", "msg_a"),
				item("inb_5", "mention", "msg_b"),
			]),
		);

		state = inboxReducer(state, inboxThreadReading("msg_a"));

		expect(
			selectInboxItems(root(state))
				.map((i) => i.id)
				.sort(),
		).toEqual(["inb_4", "inb_5"]);
	});

	it("keeps what an agent handed over with an ask (#609), and nothing for an ask without any", () => {
		let state = inboxReducer(undefined, bootstrapReceived(bootstrap));
		state = inboxReducer(
			state,
			eventsReceived([
				event("ask.created", {
					ask_id: "ask_1",
					kind: "choice",
					options: ["A", "B"],
					message_id: "msg_q",
					space_id: "spc_dm",
					context: "Two ways to migrate.",
					analyses: [
						{ option: "A", analysis: "Fast." },
						{ option: "B", analysis: "Safe." },
					],
					recommendation: "A, it is reversible.",
					no_code_reason: "a naming decision",
				}),
			]),
		);
		expect(selectInboxAsk(root(state), "msg_q")?.detail).toEqual({
			context: "Two ways to migrate.",
			analyses: [
				{ option: "A", analysis: "Fast." },
				{ option: "B", analysis: "Safe." },
			],
			recommendation: "A, it is reversible.",
			noCodeReason: "a naming decision",
		});
	});

	it("projects the asks it can see; seeing an ask doesn't mark its item done", () => {
		let state = inboxReducer(undefined, bootstrapReceived(bootstrap));
		state = inboxReducer(state, inboxLoaded([]));
		state = inboxReducer(
			state,
			eventsReceived([
				event("ask.created", {
					ask_id: "ask_1",
					kind: "approve",
					options: ["approve", "deny"],
					message_id: "msg_q",
					space_id: "spc_dm",
				}),
				event("inbox.item_created", {
					item_id: "inb_ask",
					recipient_id: "usr_anna",
					kind: "ask",
					message_id: "msg_q",
					thread_id: "msg_q",
					space_id: "spc_dm",
				}),
			]),
		);
		expect(selectInboxAsk(root(state), "msg_q")).toEqual({
			id: "ask_1",
			kind: "approve",
			state: "open",
			options: ["approve", "deny"],
			messageId: "msg_q",
			irreversible: false,
			detail: null,
		});
		expect(selectInboxItems(root(state)).map((it) => it.kind)).toEqual(["ask"]);
		expect(selectInboxItemIdsBySpace(root(state))).toEqual({});

		state = inboxReducer(
			state,
			eventsReceived([
				event("ask.answered", { ask_id: "ask_1", message_id: "msg_q", answer: "deny" }),
			]),
		);
		expect(selectInboxAsk(root(state), "msg_q")?.state).toBe("answered");
	});

	it("lists the open text asks for you per thread, newest first: a reply there answers one (#271)", () => {
		let state = inboxReducer(undefined, bootstrapReceived(bootstrap));
		state = inboxReducer(state, inboxLoaded([]));
		const ask = (id: string, kind: string, message: string, thread: string, at: string) => [
			event("ask.created", { ask_id: id, kind, message_id: message, options: [] }),
			event(
				"inbox.item_created",
				{
					item_id: `inb_${id}`,
					recipient_id: "usr_anna",
					kind: "ask",
					message_id: message,
					thread_id: thread,
					space_id: "spc_dm",
				},
				at,
			),
		];
		state = inboxReducer(
			state,
			eventsReceived([
				...ask("ask_old", "text", "msg_old", "msg_root", "2026-12-01T10:00:00Z"),
				...ask("ask_new", "text", "msg_new", "msg_root", "2026-12-01T11:00:00Z"),
				...ask("ask_pick", "choice", "msg_pick", "msg_root", "2026-12-01T12:00:00Z"),
				...ask("ask_wake", "wake", "msg_wake", "msg_root", "2026-12-01T12:30:00Z"),
				...ask("ask_other", "text", "msg_other", "msg_elsewhere", "2026-12-01T13:00:00Z"),
			]),
		);
		expect(selectOpenTextAsksByThread(root(state))).toEqual({
			msg_root: [
				{ askId: "ask_new", messageId: "msg_new" },
				{ askId: "ask_old", messageId: "msg_old" },
			],
			msg_elsewhere: [{ askId: "ask_other", messageId: "msg_other" }],
		});

		state = inboxReducer(
			state,
			eventsReceived([
				event("ask.answered", { ask_id: "ask_new", message_id: "msg_new", answer: "x" }),
				event("inbox.item_done", { item_id: "inb_ask_new", recipient_id: "usr_anna" }),
			]),
		);
		expect(selectOpenTextAsksByThread(root(state)).msg_root).toEqual([
			{ askId: "ask_old", messageId: "msg_old" },
		]);
	});

	it("marks an ask cancelled when its question is deleted (ask.cancelled)", () => {
		const state = inboxReducer(
			inboxReducer(undefined, bootstrapReceived(bootstrap)),
			eventsReceived([
				event("ask.created", {
					ask_id: "ask_1",
					kind: "approve",
					options: ["approve", "deny"],
					message_id: "msg_q",
				}),
				event("ask.cancelled", { ask_id: "ask_1", message_id: "msg_q" }),
			]),
		);
		expect(selectInboxAsk(root(state), "msg_q")?.state).toBe("cancelled");
	});
});

describe("a scheduled message that wasn't posted (#309)", () => {
	const scheduled = event("message.scheduled", {
		scheduled_id: "sch_1",
		message_id: "msg_new",
		thread_id: "msg_new",
		space_id: "spc_dev",
		author_id: "usr_anna",
		body: "Restart the swarm.",
		send_at: "2026-12-02T15:00:00Z",
	});
	const failed = event("message.schedule_failed", {
		scheduled_id: "sch_1",
		message_id: "msg_new",
		thread_id: "msg_new",
		code: "schedule_overdue",
		message: "It is more than 24 hours late.",
	});
	const itemEvent = event("inbox.item_created", {
		item_id: "inb_sch",
		recipient_id: "usr_anna",
		kind: "scheduled_message_failed",
		message_id: "msg_new",
		thread_id: "msg_new",
		space_id: "spc_dev",
		scheduled_id: "sch_1",
	});
	const open = () => {
		let state = inboxReducer(undefined, bootstrapReceived(bootstrap));
		state = inboxReducer(state, inboxLoaded([]));
		return inboxReducer(state, eventsReceived([scheduled, failed, itemEvent]));
	};

	it("shows what it said and why it failed from the author's own events", () => {
		const state = open();
		expect(selectInboxItems(root(state)).map((it) => [it.id, it.kind, it.scheduledId])).toEqual([
			["inb_sch", "scheduled_message_failed", "sch_1"],
		]);
		expect(selectScheduledNote(root(state), "sch_1")).toEqual({
			id: "sch_1",
			kind: "new_thread",
			body: "Restart the swarm.",
			failureCode: "schedule_overdue",
			failureMessage: "It is more than 24 hours late.",
		});
	});

	it("is read from list_inbox's embedded scheduled message too", () => {
		let state = inboxReducer(undefined, bootstrapReceived(bootstrap));
		const listed: InboxItem = {
			...item("inb_sch"),
			kind: "scheduled_message_failed",
			scheduledId: "sch_2",
			scheduled: {
				id: "sch_2",
				kind: "reply",
				body: "Is CI green?",
				failureCode: "thread_not_found",
				failureMessage: "no thread",
			},
		};
		state = inboxReducer(state, inboxLoaded([listed]));
		expect(selectScheduledNote(root(state), "sch_2")?.failureCode).toBe("thread_not_found");
	});

	it("marks no space or thread unread, and reading a thread doesn't remove it", () => {
		let state = open();
		expect(selectInboxItemIdsBySpace(root(state))).toEqual({});
		expect(selectInboxItemCountByThread(root(state))).toEqual({});
		state = inboxReducer(state, inboxThreadReading("msg_new"));
		expect(selectInboxItems(root(state)).map((it) => it.id)).toEqual(["inb_sch"]);
	});

	it("is forgotten when it is edited into its place, cancelled or posted", () => {
		let state = inboxReducer(
			open(),
			eventsReceived([
				event("message.schedule_edited", {
					scheduled_id: "sch_1",
					message_id: "msg_new",
					thread_id: "msg_new",
					body: "Restart the swarm on #309.",
					send_at: "2026-12-02T16:00:00Z",
					version: 2,
				}),
			]),
		);
		expect(selectScheduledNote(root(state), "sch_1")?.body).toBe("Restart the swarm on #309.");
		state = inboxReducer(
			state,
			eventsReceived([
				event("message.schedule_cancelled", {
					scheduled_id: "sch_1",
					message_id: "msg_new",
					thread_id: "msg_new",
				}),
				event("inbox.item_done", { item_id: "inb_sch", recipient_id: "usr_anna" }),
			]),
		);
		expect(selectScheduledNote(root(state), "sch_1")).toBeNull();
		expect(selectInboxItems(root(state))).toEqual([]);
	});
});
