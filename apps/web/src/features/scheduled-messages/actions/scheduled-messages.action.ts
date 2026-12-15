import { defineAction } from "@/core/actions/action";
import { withQuietFailure } from "@/core/commands/command";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { CancelScheduledMessageCommand } from "../commands/cancel-scheduled-message.command";
import { ChangeScheduleDraftCommand } from "../commands/change-schedule-draft.command";
import { EditScheduledMessageCommand } from "../commands/edit-scheduled-message.command";
import { ScheduleMessageCommand } from "../commands/schedule-message.command";
import { SendScheduledMessageNowCommand } from "../commands/send-scheduled-message-now.command";

const openedPicker = {
	open: true,
	scheduledId: "",
	body: "",
	choice: null,
	date: "",
	time: "",
	tried: false,
	sending: false,
	refusal: "",
} as const;

/**
 * Send later (#309). While a composer with something to send is on screen it publishes `scheduleScope` (the scope of its
 * time picker), `scheduleWhere` (where the message goes, for the picker to name) and `canSchedule`: `composer.sendLater`
 * opens the picker, and the picker's button runs `scheduled.schedule` with `kind`, `spaceId`, `threadId` (empty starts a
 * thread), `where`, `threadTitle`, `body` and `sendAt` (RFC 3339).
 *
 * The Scheduled list publishes each row's `scheduledId`, `body`, `where`, `date`, `time` and the picker's `scope`
 * (`scheduled-message`): `scheduled.edit` and `scheduled.reschedule` open the picker on it, whose button runs
 * `scheduled.update` (`scheduledId`, `sendAt`, and for an edit `body`); `scheduled.sendNow` posts it now and
 * `scheduled.cancel` drops it.
 */
export const scheduledMessagesActions = [
	defineAction({
		id: "composer.sendLater",
		group: "composer",
		label: "actions.composer.sendLater",
		where: "composer",
		keybinding: "mod+shift+enter",
		whileTyping: true,
		command: ({ data }) =>
			data.scheduleScope && data.canSchedule === "true"
				? ChangeScheduleDraftCommand({
						scope: data.scheduleScope,
						change: { ...openedPicker, mode: "create", where: data.scheduleWhere ?? "" },
					})
				: null,
	}),
	defineAction({
		id: "scheduled.schedule",
		group: "composer",
		label: "actions.scheduled.schedule",
		where: "global",
		command: ({ data }) =>
			data.spaceId &&
			data.body &&
			data.sendAt &&
			(data.kind === "channel" || data.kind === "direct")
				? withQuietFailure(
						ScheduleMessageCommand({
							target: {
								kind: data.kind,
								spaceId: data.spaceId,
								threadId: data.threadId || null,
								where: data.where ?? "",
								threadTitle: data.threadTitle ?? "",
							},
							body: data.body,
							sendAt: data.sendAt,
						}),
					)
				: null,
	}),
	defineAction({
		id: "scheduled.edit",
		group: "scheduled",
		label: "actions.scheduled.edit",
		where: "scheduled-message",
		keybinding: "e",
		command: ({ data }) =>
			data.scope && data.scheduledId
				? ChangeScheduleDraftCommand({
						scope: data.scope,
						change: {
							...openedPicker,
							mode: "edit",
							scheduledId: data.scheduledId,
							body: data.body ?? "",
							where: data.where ?? "",
							choice: "custom",
							date: data.date ?? "",
							time: data.time ?? "",
						},
					})
				: null,
	}),
	defineAction({
		id: "scheduled.reschedule",
		group: "scheduled",
		label: "actions.scheduled.reschedule",
		where: "scheduled-message",
		keybinding: "t",
		command: ({ data }) =>
			data.scope && data.scheduledId
				? ChangeScheduleDraftCommand({
						scope: data.scope,
						change: {
							...openedPicker,
							mode: "reschedule",
							scheduledId: data.scheduledId,
							where: data.where ?? "",
							choice: "custom",
							date: data.date ?? "",
							time: data.time ?? "",
						},
					})
				: null,
	}),
	defineAction({
		id: "scheduled.update",
		group: "scheduled",
		label: "actions.scheduled.update",
		where: "global",
		command: ({ data }) =>
			data.scheduledId && data.sendAt
				? withQuietFailure(
						EditScheduledMessageCommand({
							id: data.scheduledId,
							sendAt: data.sendAt,
							...(data.body ? { body: data.body } : {}),
						}),
					)
				: null,
	}),
	defineAction({
		id: "scheduled.sendNow",
		group: "scheduled",
		label: "actions.scheduled.sendNow",
		where: "scheduled-message",
		keybinding: "s",
		command: ({ data }) =>
			data.scheduledId ? SendScheduledMessageNowCommand({ id: data.scheduledId }) : null,
	}),
	defineAction({
		id: "scheduled.cancel",
		group: "scheduled",
		label: "actions.scheduled.cancel",
		where: "scheduled-message",
		keybinding: "shift+c",
		command: ({ data }) =>
			data.scheduledId ? CancelScheduledMessageCommand({ id: data.scheduledId }) : null,
	}),
	defineAction({
		id: "nav.scheduled",
		group: "navigation",
		label: "actions.nav.scheduled",
		where: "global",
		keybinding: "g q",
		command: () => NavigateCommand({ path: "/scheduled" }),
	}),
];
