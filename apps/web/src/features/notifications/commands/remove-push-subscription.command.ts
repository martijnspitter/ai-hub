import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IPushBrowserAdapter } from "../adapters/push-browser.adapter";
import type { IPushHubAdapter } from "../adapters/push-hub.adapter";
import { pushSubscriptionRemoved } from "../store/push.slice";

/** operationId `remove_push_subscription`: turns push off in this browser: the hub forgets the subscription, then the browser drops it. */
export const RemovePushSubscriptionCommand = defineCommand<void, void>(
	"remove_push_subscription",
	"remote",
);

export function createRemovePushSubscriptionHandler(
	hub: IPushHubAdapter,
	browser: IPushBrowserAdapter,
): CommandHandler<ReturnType<typeof RemovePushSubscriptionCommand>> {
	return async (_command, { dispatch }) => {
		const id = browser.rememberedId();
		if (id) {
			await hub.removeSubscription(id);
		}
		await browser.unsubscribe();
		dispatch(pushSubscriptionRemoved());
	};
}
