// The hub's Web Push operations (#104): the config, and a browser's subscription.
import {
	type HubApiClient,
	HubApiProblem,
	unwrap,
	unwrapNoContent,
} from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { PushConfig, PushSubscriptionJson } from "../types/notifications.types";

export interface IPushHubAdapter {
	/** `get_push_config`. */
	getConfig(): Promise<PushConfig>;
	/** `add_push_subscription`: the id the hub gives this browser (the same one when it is registered again). */
	addSubscription(subscription: PushSubscriptionJson, key: string): Promise<string>;
	/** `remove_push_subscription`. */
	removeSubscription(id: string): Promise<void>;
}

const NOT_FOUND = 404;

export const PushHubAdapterToken = createToken<IPushHubAdapter>("PushHubAdapter");

export function createPushHubAdapter(client: HubApiClient): IPushHubAdapter {
	return {
		async getConfig() {
			const config = await unwrap(client.GET("/me/push"));
			return { enabled: config.enabled, publicKey: config.public_key };
		},
		async addSubscription({ endpoint, keys }, key) {
			const created = await unwrap(
				client.POST("/me/push/subscriptions", {
					params: { header: { "Idempotency-Key": key } },
					body: { endpoint, keys },
				}),
			);
			return created.id;
		},
		async removeSubscription(id) {
			try {
				await unwrapNoContent(
					client.DELETE("/me/push/subscriptions/{subscription_id}", {
						params: { path: { subscription_id: id } },
					}),
				);
			} catch (error) {
				// Already gone (the hub drops a subscription its push service reported dead): that is what was asked.
				if (!(error instanceof HubApiProblem && error.problem.status === NOT_FOUND)) {
					throw error;
				}
			}
		},
	};
}
