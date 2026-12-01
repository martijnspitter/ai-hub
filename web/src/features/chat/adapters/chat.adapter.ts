import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { type ThreadSummary, toThread } from "@/features/channels";
import type { components } from "@/shared/api/schema.gen";
import type { DirectConversationSnapshot, Person } from "../types/chat.types";

export interface IChatAdapter {
	/** Your direct conversations, latest activity first (`list_direct_conversations`, all pages). */
	listDirectConversations(): Promise<DirectConversationSnapshot[]>;
	/** Starts, or continues, the conversation with exactly these handles (`create_direct_conversation`). */
	createDirectConversation(handles: readonly string[], key: string): Promise<string>;
	/** A direct conversation's latest threads (`list_direct_conversation_threads`). */
	listDirectConversationThreads(conversationId: string): Promise<ThreadSummary[]>;
	/** Starts a thread in a channel (`post_message`); resolves to the new message's id. */
	postMessage(channelId: string, body: string, key: string): Promise<string>;
	/** Starts a thread in a direct conversation (`post_direct_message`). */
	postDirectMessage(conversationId: string, body: string, key: string): Promise<string>;
	/** Replies in a thread of a channel or a direct conversation (`reply_to_thread`). */
	replyToThread(threadId: string, body: string, key: string): Promise<string>;
	/** Everyone in the org (`list_users`, all pages), for @ autocomplete. */
	listUsers(): Promise<Person[]>;
}

export const ChatAdapterToken = createToken<IChatAdapter>("ChatAdapter");

/** The API's page size limit. */
const PAGE = 200;
/** How many threads a conversation shows; older ones need pagination (a later slice). */
const THREADS_PAGE = 100;

export function createChatAdapter(client: HubApiClient): IChatAdapter {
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
		async listDirectConversationThreads(conversationId) {
			const page = await unwrap(
				client.GET("/conversations/{conversation_id}/threads", {
					params: { path: { conversation_id: conversationId }, query: { limit: THREADS_PAGE } },
				}),
			);
			return page.data.map(toThread);
		},
		async postMessage(channelId, body, key) {
			const message = await unwrap(
				client.POST("/channels/{channel}/messages", {
					params: { path: { channel: channelId }, header: { "Idempotency-Key": key } },
					body: { body },
				}),
			);
			return message.id;
		},
		async postDirectMessage(conversationId, body, key) {
			const message = await unwrap(
				client.POST("/conversations/{conversation_id}/messages", {
					params: {
						path: { conversation_id: conversationId },
						header: { "Idempotency-Key": key },
					},
					body: { body },
				}),
			);
			return message.id;
		},
		async replyToThread(threadId, body, key) {
			const message = await unwrap(
				client.POST("/threads/{thread_id}/replies", {
					params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
					body: { body },
				}),
			);
			return message.id;
		},
		async listUsers() {
			const out: Person[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/users", { params: { query: { limit: PAGE, ...(after ? { after } : {}) } } }),
				);
				out.push(
					...page.data.map((user) => ({
						id: user.id,
						handle: user.handle,
						displayName: user.display_name,
					})),
				);
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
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
	};
}
