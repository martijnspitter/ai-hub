import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type {
	Channel,
	ChannelWithThreads,
	Message,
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
	/** The page of a channel's (by id) threads after a cursor (`list_threads`). */
	listOlderThreads(channelId: string, after: string): Promise<ThreadsPage>;
	/** A thread and all its messages, oldest first (`get_thread`, all pages). */
	getThread(threadId: string): Promise<ThreadWithMessages>;
}

export const ChannelsAdapterToken = createToken<IChannelsAdapter>("ChannelsAdapter");

/** The API's page size limit. */
const PAGE = 200;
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
