import { defineAction } from "@/core/actions/action";
import { CloseThreadNotificationsCommand } from "../commands/close-thread-notifications.command";
import { DisableNotificationsCommand } from "../commands/disable-notifications.command";
import { EnableNotificationsCommand } from "../commands/enable-notifications.command";

/** Browser notifications for new inbox items: opt in (asks the browser for permission first) and out. */
export const notificationsActions = [
	defineAction({
		id: "notifications.enable",
		group: "preferences",
		label: "actions.notifications.enable",
		where: "global",
		command: () => EnableNotificationsCommand(),
	}),
	defineAction({
		id: "notifications.disable",
		group: "preferences",
		label: "actions.notifications.disable",
		where: "global",
		command: () => DisableNotificationsCommand(),
	}),
	// Run by an open thread (with `threadId`) when you read it.
	defineAction({
		id: "notifications.closeThread",
		group: "preferences",
		label: "actions.notifications.closeThread",
		where: "global",
		command: ({ data }) =>
			data.threadId ? CloseThreadNotificationsCommand({ threadId: data.threadId }) : null,
	}),
];
