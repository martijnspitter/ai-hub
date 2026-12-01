import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { toMessage } from "@/features/channels";
import type { InboxItem } from "../types/inbox.types";

export interface IInboxAdapter {
	/** Your open inbox items, newest first (`list_inbox`, all pages). */
	listInbox(): Promise<InboxItem[]>;
	/** Marks an item done (`complete_inbox_item`). */
	completeInboxItem(itemId: string, key: string): Promise<void>;
}

export const InboxAdapterToken = createToken<IInboxAdapter>("InboxAdapter");

const PAGE = 200;

export function createInboxAdapter(client: HubApiClient): IInboxAdapter {
	return {
		async listInbox() {
			const out: InboxItem[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/inbox", { params: { query: { limit: PAGE, ...(after ? { after } : {}) } } }),
				);
				out.push(
					...page.data.map((item) => ({
						id: item.id,
						kind: item.kind,
						state: item.state,
						messageId: item.message_id,
						threadId: item.thread_id,
						spaceId: item.channel_id,
						createdAt: item.created_at,
						message: toMessage(item.message),
					})),
				);
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
		async completeInboxItem(itemId, key) {
			await unwrap(
				client.POST("/inbox/{item_id}/done", {
					params: { path: { item_id: itemId }, header: { "Idempotency-Key": key } },
				}),
			);
		},
	};
}
