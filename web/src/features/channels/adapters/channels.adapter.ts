import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type {
	Channel,
	ChannelWithThreads,
	Message,
	ThreadSummary,
	ThreadWithMessages,
} from "../types/channel.types";
import { toChannel, toMessage, toThread } from "./messages-mapping.adapter";

export interface IChannelsAdapter {
	/** Every channel in the org (`list_channels`, all pages). */
	listChannels(): Promise<Channel[]>;
	/** A channel (by id or name) and its most recently active threads (`get_channel` + `list_threads`). */
	listThreads(channel: string): Promise<ChannelWithThreads>;
	/** A thread and all its messages, oldest first (`get_thread`, all pages). */
	getThread(threadId: string): Promise<ThreadWithMessages>;
}

export const ChannelsAdapterToken = createToken<IChannelsAdapter>("ChannelsAdapter");

/** The API's page size limit. */
const PAGE = 200;
/** How many threads a channel view shows; older ones need pagination (a later slice). */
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
			return { channel: toChannel(found), threads: page.data.map(toThread) };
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
