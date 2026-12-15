import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { scheduledMessagesActions } from "../scheduled-messages.action";

const action = (id: string) => {
	const found = scheduledMessagesActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(`no action ${id}`);
	}
	return found;
};

describe("composer.sendLater", () => {
	const sendLater = action("composer.sendLater");

	it("is ⌘⇧↵ in a composer, also while typing", () => {
		expect(sendLater).toMatchObject({
			where: "composer",
			keybinding: "mod+shift+enter",
			whileTyping: true,
		});
	});

	it("opens the picker of the composer that has something to send, naming where it goes", () => {
		expect(
			sendLater.command(
				contextOf({ scheduleScope: "c1", scheduleWhere: "#dev", canSchedule: "true" }),
			),
		).toMatchObject({
			type: "change_schedule_draft",
			payload: { scope: "c1", change: { open: true, mode: "create", where: "#dev", choice: null } },
		});
	});

	it("does nothing while the composer has nothing to send, or the picker is open", () => {
		expect(sendLater.command(contextOf({ scheduleScope: "c1", canSchedule: "false" }))).toBeNull();
		expect(sendLater.command(contextOf({ canSchedule: "true" }))).toBeNull();
	});
});

describe("scheduled.schedule", () => {
	const schedule = action("scheduled.schedule");
	const data = {
		kind: "channel",
		spaceId: "spc_dev",
		threadId: "msg_1",
		where: "#dev",
		threadTitle: "Retries",
		body: "Restart",
		sendAt: "2026-12-17T08:00:00.000Z",
	};

	it("schedules the message for the thread, and quietly: the picker says a refusal itself", () => {
		const command = schedule.command(contextOf(data));
		expect(command).toMatchObject({
			type: "schedule_message",
			meta: { quietFailure: true },
			payload: {
				target: { kind: "channel", spaceId: "spc_dev", threadId: "msg_1", where: "#dev" },
				body: "Restart",
				sendAt: "2026-12-17T08:00:00.000Z",
			},
		});
	});

	it("starts a thread when there is no thread id", () => {
		expect(schedule.command(contextOf({ ...data, threadId: "" }))).toMatchObject({
			payload: { target: { threadId: null } },
		});
	});

	it("needs a space, a text and a time", () => {
		expect(schedule.command(contextOf({ ...data, body: "" }))).toBeNull();
		expect(schedule.command(contextOf({ ...data, sendAt: "" }))).toBeNull();
		expect(schedule.command(contextOf({ ...data, spaceId: "" }))).toBeNull();
		expect(schedule.command(contextOf({ ...data, kind: "swarm" }))).toBeNull();
	});
});

describe("the selected scheduled message's actions", () => {
	const row = {
		scope: "list-1",
		scheduledId: "sch_1",
		body: "Restart",
		where: "#dev",
		date: "2026-12-18",
		time: "14:05",
	};

	it("edit opens the picker on it with its text and time", () => {
		expect(action("scheduled.edit").where).toBe("scheduled-message");
		expect(action("scheduled.edit").command(contextOf(row))).toMatchObject({
			payload: {
				scope: "list-1",
				change: {
					open: true,
					mode: "edit",
					scheduledId: "sch_1",
					body: "Restart",
					choice: "custom",
					date: "2026-12-18",
					time: "14:05",
				},
			},
		});
	});

	it("reschedule opens it without the text", () => {
		expect(action("scheduled.reschedule").command(contextOf(row))).toMatchObject({
			payload: { change: { mode: "reschedule", scheduledId: "sch_1", body: "" } },
		});
	});

	it("update saves the new time, and the text only when there is one", () => {
		const update = action("scheduled.update");
		expect(
			update.command(contextOf({ scheduledId: "sch_1", sendAt: "2026-12-18T13:05:00.000Z" })),
		).toMatchObject({
			type: "edit_scheduled_message",
			meta: { quietFailure: true },
			payload: { id: "sch_1", sendAt: "2026-12-18T13:05:00.000Z" },
		});
		expect(
			update.command(contextOf({ scheduledId: "sch_1", sendAt: "x", body: "New" })),
		).toMatchObject({ payload: { body: "New" } });
		expect(update.command(contextOf({ scheduledId: "sch_1" }))).toBeNull();
	});

	it("send now and cancel act on the selected message", () => {
		expect(action("scheduled.sendNow").command(contextOf(row))).toMatchObject({
			type: "send_scheduled_message_now",
			payload: { id: "sch_1" },
		});
		expect(action("scheduled.cancel").command(contextOf(row))).toMatchObject({
			type: "cancel_scheduled_message",
			payload: { id: "sch_1" },
		});
		expect(action("scheduled.cancel").command(contextOf({}))).toBeNull();
	});
});

describe("nav.scheduled", () => {
	it("goes to the Scheduled list with g q", () => {
		const nav = action("nav.scheduled");
		expect(nav.keybinding).toBe("g q");
		expect(nav.command(contextOf({}))).toMatchObject({ payload: { path: "/scheduled" } });
	});
});
