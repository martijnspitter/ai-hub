import { defineAction } from "@/core/actions/action";
import { AddPushSubscriptionCommand } from "../commands/add-push-subscription.command";
import { RemovePushSubscriptionCommand } from "../commands/remove-push-subscription.command";

/**
 * Web Push in this browser (#104, #427), for when no tab is open. `push.enable` needs the `userId` it is for and the
 * hub's `publicKey`; `push.disable` needs nothing.
 */
export const pushActions = [
	defineAction({
		id: "push.enable",
		group: "preferences",
		label: "actions.push.enable",
		where: "global",
		command: ({ data }) =>
			data.userId && data.publicKey
				? AddPushSubscriptionCommand({ userId: data.userId, publicKey: data.publicKey })
				: null,
	}),
	defineAction({
		id: "push.disable",
		group: "preferences",
		label: "actions.push.disable",
		where: "global",
		command: () => RemovePushSubscriptionCommand(),
	}),
];
