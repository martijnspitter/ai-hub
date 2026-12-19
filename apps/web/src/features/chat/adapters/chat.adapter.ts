import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { type ThreadsPage, toThread } from "@/features/channels";
import type { components } from "@/shared/api/schema.gen";
import type { DirectConversationSnapshot, Person } from "../types/chat.types";

export interface IChatAdapter {
	/** Your direct conversations, latest activity first (`list_direct_conversations`, all pages). */
	listDirectConversations(): Promise<DirectConversationSnapshot[]>;
	/** Starts, or continues, the conversation with exactly these handles (`create_direct_conversation`). */
	createDirectConversation(handles: readonly string[], key: string): Promise<string>;
	/** A page of a direct conversation's threads (`list_direct_conversation_threads`): the latest, or those after a cursor. */
	listDirectConversationThreads(conversationId: string, after?: string): Promise<ThreadsPage>;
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
	/** Everyone in the org (`list_users`, all pages), for @ autocomplete. */
	listUsers(): Promise<Person[]>;
}

export const ChatAdapterToken = createToken<IChatAdapter>("ChatAdapter");

/** The API's page size limit. */
const PAGE = 200;
/** How many threads a conversation loads at a time; older ones load on request. */
const THREADS_PAGE = 100;

/** Send later (#309): with `send_at` the hub answers 202 with the scheduled message, whose id these resolve to. */
const later = (sendAt?: string) => (sendAt ? { send_at: sendAt } : {});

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
		starred: conversation.starred === true,
	};
}
