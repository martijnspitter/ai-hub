import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { ScheduledMessage } from "../../types/scheduled-message.types";
import {
	scheduledMessagesLoaded,
	scheduledMessagesReducer,
	selectScheduledById,
	selectScheduledLoaded,
} from "../scheduled-messages.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
let seq = 0;
const event = (type: string, payload: HubEvent["payload"]) =>
	({
		seq: ++seq,
		id: `evt_${seq}`,
		type,
		occurred_at: "2026-12-17T08:00:00Z",
		actor: anna,
		subject: "scheduled:usr_anna",
		payload,
	}) satisfies HubEvent;

const scheduled = (id: string, over: Record<string, unknown> = {}) =>
	event("message.scheduled", {
		scheduled_id: id,
		message_id: "msg_new",
		thread_id: "msg_new",
		space_id: "spc_dev",
		author_id: "usr_anna",
		body: "Hello",
		send_at: "2026-12-17T08:00:00Z",
		...over,
	});
const edited = (id: string, version: number, body = "Edited") =>
	event("message.schedule_edited", {
		scheduled_id: id,
		message_id: "msg_new",
		thread_id: "msg_new",
		body,
		send_at: "2026-12-18T09:00:00Z",
		version,
	});
const failed = (id: string) =>
	event("message.schedule_failed", {
		scheduled_id: id,
		message_id: "msg_new",
		thread_id: "msg_new",
		code: "schedule_overdue",
		message: "More than 24 hours late.",
	});
const cancelled = (id: string) =>
	event("message.schedule_cancelled", {
		scheduled_id: id,
		message_id: "msg_new",
		thread_id: "msg_new",
	});
const posted = (scheduledId?: string) =>
	event("message.posted", {
		message_id: "msg_new",
		thread_id: "msg_new",
		space_id: "spc_dev",
		author_id: "usr_anna",
		body: "Hello",
		...(scheduledId ? { scheduled_id: scheduledId } : {}),
	});

const root = (state: ReturnType<typeof scheduledMessagesReducer>) => ({ scheduledMessages: state });
const apply = (state: ReturnType<typeof scheduledMessagesReducer>, ...events: HubEvent[]) =>
	scheduledMessagesReducer(state, eventsReceived(events));
const initial = () => scheduledMessagesReducer(undefined, { type: "init" });

const snapshot = (id: string, over: Partial<ScheduledMessage> = {}): ScheduledMessage => ({
	id,
	spaceId: "spc_dev",
	threadId: null,
	body: "Hello",
	sendAt: "2026-12-17T08:00:00Z",
	version: 1,
	state: "pending",
	failure: null,
	...over,
});

describe("scheduled messages slice", () => {
	it("is not loaded until the first read answered", () => {
		const state = initial();
		expect(selectScheduledLoaded(root(state))).toBe(false);
		expect(selectScheduledById(root(state))).toEqual({});
	});

	it("message.scheduled adds a pending one: a new thread when its thread is its own message, else a reply", () => {
		const state = apply(
			initial(),
			scheduled("sch_1"),
			scheduled("sch_2", { message_id: "msg_r", thread_id: "msg_t" }),
		);
		expect(selectScheduledById(root(state))).toEqual({
			sch_1: snapshot("sch_1"),
			sch_2: snapshot("sch_2", { threadId: "msg_t" }),
		});
	});

	it("message.schedule_edited changes its text, time and version; an older edit changes nothing", () => {
		let state = apply(initial(), scheduled("sch_1"), edited("sch_1", 2));
		expect(selectScheduledById(root(state)).sch_1).toMatchObject({
			body: "Edited",
			sendAt: "2026-12-18T09:00:00Z",
			version: 2,
		});
		state = apply(state, edited("sch_1", 2, "Again"), edited("sch_1", 1, "Older"));
		expect(selectScheduledById(root(state)).sch_1?.body).toBe("Edited");
	});

	it("an edit for one that is not known is ignored: the read that follows has it", () => {
		expect(selectScheduledById(root(apply(initial(), edited("sch_9", 2))))).toEqual({});
	});

	it("message.schedule_failed marks it failed, with the reason, and keeps its text", () => {
		const state = apply(initial(), scheduled("sch_1"), failed("sch_1"));
		expect(selectScheduledById(root(state)).sch_1).toMatchObject({
			state: "failed",
			body: "Hello",
			failure: { code: "schedule_overdue", message: "More than 24 hours late." },
		});
	});

	it("message.schedule_cancelled and the message.posted that carries its id take it away", () => {
		const state = apply(initial(), scheduled("sch_1"), scheduled("sch_2"), scheduled("sch_3"));
		expect(
			Object.keys(selectScheduledById(root(apply(state, cancelled("sch_1"), posted("sch_2"))))),
		).toEqual(["sch_3"]);
	});

	it("a message.posted of an ordinary message changes nothing", () => {
		const state = apply(initial(), scheduled("sch_1"), posted());
		expect(Object.keys(selectScheduledById(root(state)))).toEqual(["sch_1"]);
	});

	it("a read seeds the list and merges: the newest version wins, a failure beats its pending copy", () => {
		let state = apply(
			initial(),
			scheduled("sch_1"),
			edited("sch_1", 3, "Newest"),
			scheduled("sch_2"),
		);
		state = scheduledMessagesReducer(
			state,
			scheduledMessagesLoaded([
				snapshot("sch_1", { version: 2, body: "Older" }),
				snapshot("sch_2", { state: "failed", failure: { code: "x", message: "y" } }),
				snapshot("sch_3"),
			]),
		);
		expect(selectScheduledLoaded(root(state))).toBe(true);
		const byId = selectScheduledById(root(state));
		expect(byId.sch_1?.body).toBe("Newest");
		expect(byId.sch_2?.state).toBe("failed");
		expect(byId.sch_3).toBeDefined();
	});

	it("a read taken before a cancel or a send does not bring it back", () => {
		let state = apply(
			initial(),
			scheduled("sch_1"),
			scheduled("sch_2"),
			cancelled("sch_1"),
			posted("sch_2"),
		);
		state = scheduledMessagesReducer(
			state,
			scheduledMessagesLoaded([snapshot("sch_1"), snapshot("sch_2")]),
		);
		expect(selectScheduledById(root(state))).toEqual({});
	});

	it("is empty again after signing out", () => {
		const state = scheduledMessagesReducer(
			apply(initial(), scheduled("sch_1"), failed("sch_1")),
			signedOut(),
		);
		expect(selectScheduledById(root(state))).toEqual({});
		expect(selectScheduledLoaded(root(state))).toBe(false);
	});
});
