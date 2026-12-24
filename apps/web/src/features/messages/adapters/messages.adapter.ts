import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";

export interface IMessagesAdapter {
	/** Starts a thread in a channel (`post_message`), in `repo` when one was chosen; resolves to the new message's id. */
	postMessage(
		channelId: string,
		body: string,
		key: string,
		repo?: string,
		sendAt?: string,
	): Promise<string>;
	/** Starts a thread in a direct conversation (`post_direct_message`). */
	postDirectMessage(
		conversationId: string,
		body: string,
		key: string,
		sendAt?: string,
		addressed?: readonly string[],
	): Promise<string>;
	/** Replies in a thread of a channel or a direct conversation (`reply_to_thread`). */
	replyToThread(
		threadId: string,
		body: string,
		key: string,
		answersAskId?: string,
		sendAt?: string,
	): Promise<string>;
}

export const MessagesAdapterToken = createToken<IMessagesAdapter>("MessagesAdapter");

/** Send later (#309): with `send_at` the hub answers 202 with the scheduled message, whose id these resolve to. */
const later = (sendAt?: string) => (sendAt ? { send_at: sendAt } : {});

export function createMessagesAdapter(client: HubApiClient): IMessagesAdapter {
	return {
		async postMessage(channelId, body, key, repo, sendAt) {
			const message = await unwrap(
				client.POST("/channels/{channel}/messages", {
					params: { path: { channel: channelId }, header: { "Idempotency-Key": key } },
					body: { body, ...(repo ? { repo } : {}), ...later(sendAt) },
				}),
			);
			return message.id;
		},
		async postDirectMessage(conversationId, body, key, sendAt, addressed) {
			const message = await unwrap(
				client.POST("/conversations/{conversation_id}/messages", {
					params: {
						path: { conversation_id: conversationId },
						header: { "Idempotency-Key": key },
					},
					body: {
						body,
						...(addressed?.length ? { addressed: [...addressed] } : {}),
						...later(sendAt),
					},
				}),
			);
			return message.id;
		},
		async replyToThread(threadId, body, key, answersAskId, sendAt) {
			const message = await unwrap(
				client.POST("/threads/{thread_id}/replies", {
					params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
					body: {
						body,
						...(answersAskId ? { answers_ask_id: answersAskId } : {}),
						...later(sendAt),
					},
				}),
			);
			return message.id;
		},
	};
}
