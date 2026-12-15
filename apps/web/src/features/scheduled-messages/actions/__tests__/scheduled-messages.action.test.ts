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

describe("the selected scheduled message's actions", () => {
	const row = {
		scope: "list-1",
		scheduledId: "sch_1",
		version: "2",
		state: "pending",
		body: "Restart",
		snippet: "Restart",
		where: "#dev",
		date: "2026-12-18",
		time: "14:05",
	};
	const failed = { ...row, state: "failed" };

	it("edit opens the picker on it with its text, time and version", () => {
		expect(action("scheduled.edit").where).toBe("scheduled-message");
		expect(action("scheduled.edit").command(contextOf(row))).toMatchObject({
			payload: {
				scope: "list-1",
				change: {
					open: true,
					mode: "edit",
					scheduledId: "sch_1",
					version: 2,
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
			payload: { change: { mode: "reschedule", scheduledId: "sch_1", version: 2, body: "" } },
		});
	});

	it("update saves the new time at the version read, and the text only when there is one", () => {
		const update = action("scheduled.update");
		expect(
			update.command(
				contextOf({ scheduledId: "sch_1", version: "2", sendAt: "2026-12-18T13:05:00.000Z" }),
			),
		).toMatchObject({
			type: "edit_scheduled_message",
			meta: { quietFailure: true },
			payload: { id: "sch_1", version: 2, sendAt: "2026-12-18T13:05:00.000Z" },
		});
		expect(
			update.command(contextOf({ scheduledId: "sch_1", version: "2", sendAt: "x", body: "New" })),
		).toMatchObject({ payload: { body: "New" } });
		expect(update.command(contextOf({ scheduledId: "sch_1", version: "2" }))).toBeNull();
		expect(update.command(contextOf({ scheduledId: "sch_1", sendAt: "x" }))).toBeNull();
	});

	it("send now posts the selected message", () => {
		expect(action("scheduled.sendNow").command(contextOf(row))).toMatchObject({
			type: "send_scheduled_message_now",
			payload: { id: "sch_1" },
		});
	});

	it("a failed message can only be cancelled: it is not edited, moved or sent", () => {
		expect(action("scheduled.edit").command(contextOf(failed))).toBeNull();
		expect(action("scheduled.reschedule").command(contextOf(failed))).toBeNull();
		expect(action("scheduled.sendNow").command(contextOf(failed))).toBeNull();
		expect(action("scheduled.askCancel").command(contextOf(failed))).not.toBeNull();
	});

	it("cancel asks first: its key opens the question, naming where it was going", () => {
		expect(action("scheduled.askCancel")).toMatchObject({
			where: "scheduled-message",
			keybinding: "shift+c",
		});
		expect(action("scheduled.askCancel").command(contextOf(row))).toMatchObject({
			type: "change_scheduled_cancellation",
			payload: {
				scope: "list-1",
				cancellation: { id: "sch_1", where: "#dev", snippet: "Restart" },
			},
		});
		expect(action("scheduled.askCancel").command(contextOf({}))).toBeNull();
	});

	it("dropping the question and the confirmation are separate actions", () => {
		expect(action("scheduled.dropCancel").command(contextOf({ scope: "list-1" }))).toMatchObject({
			type: "change_scheduled_cancellation",
			payload: { scope: "list-1", cancellation: null },
		});
		expect(action("scheduled.cancel").command(contextOf({ scheduledId: "sch_1" }))).toMatchObject({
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
