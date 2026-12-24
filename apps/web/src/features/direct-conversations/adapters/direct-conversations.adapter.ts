import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { type ThreadsPage, toThread } from "@/features/channels";
import type { components } from "@/shared/api/schema.gen";
import type { DirectConversationSnapshot } from "../types/direct-conversation.types";

export interface IDirectConversationsAdapter {
	/** Your direct conversations, latest activity first (`list_direct_conversations`, all pages). */
	listDirectConversations(): Promise<DirectConversationSnapshot[]>;
	/** Starts, or continues, the conversation with exactly these handles (`create_direct_conversation`). */
	createDirectConversation(handles: readonly string[], key: string): Promise<string>;
	/** A page of a direct conversation's threads (`list_direct_conversation_threads`): the latest, or those after a cursor. */
	listDirectConversationThreads(conversationId: string, after?: string): Promise<ThreadsPage>;
}

export const DirectConversationsAdapterToken = createToken<IDirectConversationsAdapter>(
	"DirectConversationsAdapter",
);

/** The API's page size limit. */
const PAGE = 200;
/** How many threads a conversation loads at a time; older ones load on request. */
const THREADS_PAGE = 100;

export function createDirectConversationsAdapter(
	client: HubApiClient,
): IDirectConversationsAdapter {
	return {
		async listDirectConversations() {
			const out: DirectConversationSnapshot[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/conversations", {
						params: { query: { limit: PAGE, ...(after ? { after } : {}) } },
					}),
				);
				out.push(...page.data.map(toConversation));
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
		async createDirectConversation(handles, key) {
			const conversation = await unwrap(
				client.POST("/conversations", {
					params: { header: { "Idempotency-Key": key } },
					body: { participants: [...handles] },
				}),
			);
			return conversation.id;
		},
		async listDirectConversationThreads(conversationId, after) {
			const page = await unwrap(
				client.GET("/conversations/{conversation_id}/threads", {
					params: {
						path: { conversation_id: conversationId },
						query: { limit: THREADS_PAGE, ...(after ? { after } : {}) },
					},
				}),
			);
			return {
				spaceId: conversationId,
				threads: page.data.map(toThread),
				nextCursor: page.next_cursor ?? null,
			};
		},
	};
}

type ApiDirectConversation = components["schemas"]["DirectConversation"];

function toConversation(conversation: ApiDirectConversation): DirectConversationSnapshot {
	return {
		conversation: {
			id: conversation.id,
			participantIds: conversation.participants.map((participant) => participant.id),
			createdAt: conversation.created_at,
			lastActivityAt: conversation.last_activity_at ?? null,
		},
		participants: conversation.participants,
		starred: conversation.starred === true,
	};
}
