import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";

export interface IStarsAdapter {
	/** Stars a channel (by id) for you, or takes the star away (`set_channel_star`); it arrives as `space.star_set`. */
	setChannelStar(channelId: string, starred: boolean, key: string): Promise<void>;
	/** The same for a direct conversation (`set_direct_conversation_star`). */
	setDirectConversationStar(conversationId: string, starred: boolean, key: string): Promise<void>;
}

export const StarsAdapterToken = createToken<IStarsAdapter>("StarsAdapter");

export function createStarsAdapter(client: HubApiClient): IStarsAdapter {
	return {
		async setChannelStar(channelId, starred, key) {
			await unwrap(
				client.POST("/channels/{channel}/star", {
					params: { path: { channel: channelId }, header: { "Idempotency-Key": key } },
					body: { starred },
				}),
			);
		},
		async setDirectConversationStar(conversationId, starred, key) {
			await unwrap(
				client.POST("/conversations/{conversation_id}/star", {
					params: {
						path: { conversation_id: conversationId },
						header: { "Idempotency-Key": key },
					},
					body: { starred },
				}),
			);
		},
	};
}
