import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type {
	Channel,
	ChannelWithThreads,
	Message,
	ThreadSummary,
	ThreadWithMessages,
} from "../types/channel.types";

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

type ApiChannel = components["schemas"]["Channel"];
type ApiThread = components["schemas"]["Thread"];
type ApiMessage = components["schemas"]["Message"];

function toChannel(channel: ApiChannel): Channel {
	return { id: channel.id, name: channel.name, topic: channel.topic };
}

function toThread(thread: ApiThread): ThreadSummary {
	return {
		id: thread.id,
		channelId: thread.channel_id,
		root: toMessage(thread.root),
		replyCount: thread.reply_count,
		lastActivityAt: thread.last_activity_at,
	};
}

function toMessage(message: ApiMessage): Message {
	return {
		id: message.id,
		threadId: message.thread_id,
		channelId: message.channel_id,
		author: message.author,
		body: message.body,
		via: message.via && (message.via.harness || message.via.label) ? message.via : null,
		createdAt: message.created_at,
	};
}
