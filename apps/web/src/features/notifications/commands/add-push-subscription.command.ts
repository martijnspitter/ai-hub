import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IPushBrowserAdapter } from "../adapters/push-browser.adapter";
import type { IPushHubAdapter } from "../adapters/push-hub.adapter";
import { toPushTexts } from "../services/push-texts.mapper";
import { pushSubscriptionChanged } from "../store/push.slice";

/**
 * operationId `add_push_subscription`: turns on push in this browser for `userId`. Asks for permission, registers the
 * service worker and subscribes with the hub's public key, then sends the subscription to the hub. A browser that
 * says no (permission, push service) is not a failure: the state shows why it stayed off.
 */
export const AddPushSubscriptionCommand = defineCommand<
	{ readonly userId: string; readonly publicKey: string },
	void
>("add_push_subscription", "remote");

export function createAddPushSubscriptionHandler(
	hub: IPushHubAdapter,
	browser: IPushBrowserAdapter,
): CommandHandler<ReturnType<typeof AddPushSubscriptionCommand>> {
	return async (command, { dispatch }) => {
		const permission = await browser.requestPermission();
		const subscription =
			permission === "granted"
				? await browser.subscribe(command.payload.publicKey, toPushTexts())
				: null;
		if (!subscription) {
			dispatch(pushSubscriptionChanged({ permission, subscriptionId: null }));
			return;
		}
		let id: string;
		try {
			id = await hub.addSubscription(subscription, idempotencyKeyOf(command));
		} catch (error) {
			// The hub didn't take it: this browser must not keep one the hub doesn't know.
			await browser.unsubscribe();
			throw error;
		}
		browser.remember(command.payload.userId, id);
		dispatch(pushSubscriptionChanged({ permission, subscriptionId: id }));
	};
}
