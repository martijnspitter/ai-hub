import { defineAction } from "@/core/actions/action";
import { withQuietFailure } from "@/core/commands/command";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { CancelScheduledMessageCommand } from "../commands/cancel-scheduled-message.command";
import { ChangeScheduleDraftCommand } from "../commands/change-schedule-draft.command";
import { ChangeScheduledCancellationCommand } from "../commands/change-scheduled-cancellation.command";
import { EditScheduledMessageCommand } from "../commands/edit-scheduled-message.command";
import { SendScheduledMessageNowCommand } from "../commands/send-scheduled-message-now.command";

const openedPicker = {
	open: true,
	scheduledId: "",
	version: 0,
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
 * opens the picker, and the picker's button runs the messages feature's `message.send` with a `sendAt` (RFC 3339).
 *
 * The Scheduled list publishes each row's `scheduledId`, `version`, `state` (`pending` or `failed`), `body`, `snippet`,
 * `where`, `date`, `time` and the picker's `scope` (`scheduled-message`): `scheduled.edit` and `scheduled.reschedule` open the
 * picker on it, whose button runs `scheduled.update` (`scheduledId`, `version`, `sendAt`, and for an edit `body`);
 * `scheduled.sendNow` posts it now. A failed one can only be cancelled. Cancelling erases the text with no undo, so
 * `scheduled.askCancel` asks first (`scheduled.dropCancel` drops the question) and `scheduled.cancel` is the confirmation.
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
		id: "scheduled.edit",
		group: "scheduled",
		label: "actions.scheduled.edit",
		where: "scheduled-message",
		keybinding: "e",
		command: ({ data }) =>
			data.scope && data.scheduledId && data.state !== "failed"
				? ChangeScheduleDraftCommand({
						scope: data.scope,
						change: {
							...openedPicker,
							mode: "edit",
							scheduledId: data.scheduledId,
							version: Number(data.version),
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
			data.scope && data.scheduledId && data.state !== "failed"
				? ChangeScheduleDraftCommand({
						scope: data.scope,
						change: {
							...openedPicker,
							mode: "reschedule",
							scheduledId: data.scheduledId,
							version: Number(data.version),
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
			data.scheduledId && data.version && data.sendAt
				? withQuietFailure(
						EditScheduledMessageCommand({
							id: data.scheduledId,
							version: Number(data.version),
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
			data.scheduledId && data.state !== "failed"
				? SendScheduledMessageNowCommand({ id: data.scheduledId })
				: null,
	}),
	defineAction({
		id: "scheduled.askCancel",
		group: "scheduled",
		label: "actions.scheduled.askCancel",
		where: "scheduled-message",
		keybinding: "shift+c",
		command: ({ data }) =>
			data.scope && data.scheduledId
				? ChangeScheduledCancellationCommand({
						scope: data.scope,
						cancellation: {
							id: data.scheduledId,
							where: data.where ?? "",
							snippet: data.snippet ?? "",
						},
					})
				: null,
	}),
	defineAction({
		id: "scheduled.dropCancel",
		group: "scheduled",
		label: "actions.scheduled.dropCancel",
		where: "global",
		command: ({ data }) =>
			data.scope
				? ChangeScheduledCancellationCommand({ scope: data.scope, cancellation: null })
				: null,
	}),
	defineAction({
		id: "scheduled.cancel",
		group: "scheduled",
		label: "actions.scheduled.cancel",
		where: "global",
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
