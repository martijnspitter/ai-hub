import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type {
	Channel,
	ChannelWithThreads,
	Message,
	NotifyMode,
	SidebarThreads,
	ThreadSummary,
	ThreadsPage,
	ThreadWithMessages,
} from "../types/channel.types";
import { toChannel, toMessage, toThread } from "./messages-mapping.adapter";

export interface IChannelsAdapter {
	/** Every channel in the org (`list_channels`, all pages). */
	listChannels(): Promise<Channel[]>;
	/** A channel (by id or name) and its most recently active threads (`get_channel` + `list_threads`). */
	listThreads(channel: string): Promise<ChannelWithThreads>;
	/**
	 * The threads the sidebar shows under a channel (by id), `SIDEBAR_THREADS` at most (`list_threads`): those of your
	 * unit (`participant=me`), else the channel's most recently active ones (#553).
	 */
	listSidebarThreads(channelId: string): Promise<SidebarThreads>;
	/** The page of a channel's (by id) threads after a cursor (`list_threads`). */
	listOlderThreads(channelId: string, after: string): Promise<ThreadsPage>;
	/** Joins a channel by name (`join_channel`); a no-op for members. Resolves to the channel's name. */
	joinChannel(channel: string, key: string): Promise<string>;
	/** Creates a channel and joins you to it (`create_channel`). Resolves to its name as the hub normalised it. */
	createChannel(name: string, topic: string, key: string): Promise<string>;
	/** A thread and all its messages, oldest first (`get_thread`, all pages). */
	getThread(threadId: string): Promise<ThreadWithMessages>;
	/** A channel's archived threads, the first page (`list_threads` with `archived=true`). */
	listArchivedThreads(channel: string): Promise<readonly ThreadSummary[]>;
	/** Opens a closed or archived thread again (`reopen_thread`); it arrives as `thread.reopened`. */
	reopenThread(threadId: string, key: string): Promise<void>;
	/** Puts your reaction on a message (`add_reaction`); it arrives as `reaction.added`. */
	addReaction(messageId: string, emoji: string, key: string): Promise<void>;
	/** Takes your reaction back (`remove_reaction`); it arrives as `reaction.removed`. */
	removeReaction(messageId: string, emoji: string, key: string): Promise<void>;
	/** Mutes, follows or resets a channel for you (`set_channel_notify`); it arrives as `space.notify_set`. */
	setChannelNotify(channelId: string, mode: NotifyMode, key: string): Promise<void>;
	/** Sets a channel's repo, or with "" clears it (`set_channel_repo`); it arrives as `channel.repo_set`. */
	setChannelRepo(channelId: string, repo: string, key: string): Promise<void>;
	/** Mutes, follows or resets a thread for you (`set_thread_notify`); it arrives as `thread.notify_set`. */
	setThreadNotify(threadId: string, mode: NotifyMode, key: string): Promise<void>;
}

export const ChannelsAdapterToken = createToken<IChannelsAdapter>("ChannelsAdapter");

/** The API's page size limit. */
const PAGE = 200;
/** How many threads the sidebar shows under a channel. */
const SIDEBAR_THREADS = 5;
/** How many threads a channel view loads at a time; older ones load on request. */
const THREADS_PAGE = 100;

export function createChannelsAdapter(client: HubApiClient): IChannelsAdapter {
	return {
		async listChannels() {
			const out: Channel[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/channels", {
						params: { query: { limit: PAGE, ...(after ? { after } : {}) } },
					}),
				);
				out.push(...page.data.map(toChannel));
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
		async listThreads(channel) {
			const path = { params: { path: { channel } } };
			const [found, page] = await Promise.all([
				unwrap(client.GET("/channels/{channel}", path)),
				unwrap(
					client.GET("/channels/{channel}/threads", {
						params: { path: { channel }, query: { limit: THREADS_PAGE } },
					}),
				),
			]);
			return {
				channel: toChannel(found),
				threads: page.data.map(toThread),
				nextCursor: page.next_cursor ?? null,
			};
		},
		async listSidebarThreads(channelId) {
			const path = { channel: channelId };
			const mine = await unwrap(
				client.GET("/channels/{channel}/threads", {
					params: { path, query: { limit: SIDEBAR_THREADS, participant: "me" } },
				}),
			);
			if (mine.data.length > 0) {
				return { kind: "mine", threads: mine.data.map(toThread) };
			}
			const active = await unwrap(
				client.GET("/channels/{channel}/threads", {
					params: { path, query: { limit: SIDEBAR_THREADS } },
				}),
			);
			return { kind: "active", threads: active.data.map(toThread) };
		},
		async listOlderThreads(channelId, after) {
			const page = await unwrap(
				client.GET("/channels/{channel}/threads", {
					params: { path: { channel: channelId }, query: { limit: THREADS_PAGE, after } },
				}),
			);
			return {
				spaceId: channelId,
				threads: page.data.map(toThread),
				nextCursor: page.next_cursor ?? null,
			};
		},
		async joinChannel(channel, key) {
			const joined = await unwrap(
				client.POST("/channels/{channel}/join", {
					params: { path: { channel }, header: { "Idempotency-Key": key } },
				}),
			);
			return joined.name;
		},
		async createChannel(name, topic, key) {
			const created = await unwrap(
				client.POST("/channels", {
					params: { header: { "Idempotency-Key": key } },
					body: { name, ...(topic === "" ? {} : { topic }) },
				}),
			);
			return created.name;
		},
		async listArchivedThreads(channel) {
			const page = await unwrap(
				client.GET("/channels/{channel}/threads", {
					params: { path: { channel }, query: { limit: THREADS_PAGE, archived: true } },
				}),
			);
			return page.data.map(toThread);
		},
		async reopenThread(threadId, key) {
			await unwrap(
				client.POST("/threads/{thread_id}/reopen", {
					params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
				}),
			);
		},
		async addReaction(messageId, emoji, key) {
			await unwrap(
				client.POST("/messages/{message_id}/reactions", {
					params: { path: { message_id: messageId }, header: { "Idempotency-Key": key } },
					body: { emoji: emoji as components["schemas"]["ReactionEmoji"] },
				}),
			);
		},
		async removeReaction(messageId, emoji, key) {
			await unwrap(
				client.DELETE("/messages/{message_id}/reactions/{emoji}", {
					params: {
						path: { message_id: messageId, emoji },
						header: { "Idempotency-Key": key },
					},
				}),
			);
		},
		async setChannelNotify(channelId, mode, key) {
			await unwrap(
				client.POST("/channels/{channel}/notify", {
					params: { path: { channel: channelId }, header: { "Idempotency-Key": key } },
					body: { mode },
				}),
			);
		},
		async setChannelRepo(channelId, repo, key) {
			await unwrap(
				client.POST("/channels/{channel}/repo", {
					params: { path: { channel: channelId }, header: { "Idempotency-Key": key } },
					body: { repo },
				}),
			);
		},
		async setThreadNotify(threadId, mode, key) {
			await unwrap(
				client.POST("/threads/{thread_id}/notify", {
					params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
					body: { mode },
				}),
			);
		},
		async getThread(threadId) {
			const messages: Message[] = [];
			let thread: ThreadSummary | null = null;
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/threads/{thread_id}", {
						params: {
							path: { thread_id: threadId },
							query: { limit: PAGE, ...(after ? { after } : {}) },
						},
					}),
				);
				thread = toThread(page.thread);
				messages.push(...page.messages.map(toMessage));
				after = page.next_cursor ?? undefined;
			} while (after);
			return { thread, messages };
		},
	};
}
