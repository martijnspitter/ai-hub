import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { toAskDetail } from "@/features/asks";
import { toMessage } from "@/features/channels";
import type { components } from "@/shared/api/schema.gen";
import type { InboxAsk, InboxItem, InboxScheduled } from "../types/inbox.types";

export interface IInboxAdapter {
	/** Your open inbox items, newest first (`list_inbox`, all pages). */
	listInbox(): Promise<InboxItem[]>;
	/** Marks an item done (`complete_inbox_item`). */
	completeInboxItem(itemId: string, key: string): Promise<void>;
	/** Marks your open mention, dm and reply items in a thread done, up to a seq (`mark_thread_read`). */
	markThreadRead(threadId: string, upToSeq: number, key: string): Promise<void>;
	/** Answers an ask that is for you (`answer_ask`). */
	answerAsk(askId: string, answer: string, key: string, note?: string): Promise<void>;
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
						ask: item.ask ? toAsk(item.ask) : null,
						scheduledId: item.scheduled_message?.id ?? "",
						scheduled: item.scheduled_message ? toScheduled(item.scheduled_message) : null,
					})),
				);
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
		async answerAsk(askId, answer, key, note) {
			await unwrap(
				client.POST("/asks/{ask_id}/answer", {
					params: { path: { ask_id: askId }, header: { "Idempotency-Key": key } },
					body: note ? { answer, note } : { answer },
				}),
			);
		},
		async markThreadRead(threadId, upToSeq, key) {
			await unwrap(
				client.POST("/threads/{thread_id}/read", {
					params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
					body: { up_to_seq: upToSeq },
				}),
			);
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

function toScheduled(scheduled: components["schemas"]["ScheduledMessage"]): InboxScheduled {
	return {
		id: scheduled.id,
		kind: scheduled.kind,
		body: scheduled.body,
		failureCode: scheduled.failure?.code ?? "",
		failureMessage: scheduled.failure?.message ?? "",
	};
}

function toAsk(ask: components["schemas"]["Ask"]): InboxAsk {
	return {
		id: ask.id,
		kind: ask.kind,
		state: ask.state,
		options: ask.options,
		messageId: ask.message_id,
		irreversible: ask.irreversible === true,
		detail: toAskDetail(ask),
	};
}
