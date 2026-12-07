import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { SearchContextMessage, SearchHit, SearchPage } from "../types/search.types";

type ApiSearchHit = components["schemas"]["SearchHit"];

export interface ISearchAdapter {
	/** A page of threads that match, best first (`search`). */
	search(
		query: string,
		after: string | null,
		limit: number,
		signal?: AbortSignal,
	): Promise<SearchPage>;
	/** The messages around a hit: the root, then the hit with one message before and after it (`get_thread` with `around`). */
	readContext(
		threadId: string,
		messageId: string,
		signal?: AbortSignal,
	): Promise<SearchContextMessage[]>;
}

/** How many messages before and after a hit the detail pane shows. */
export const contextAround = 1;

export const SearchAdapterToken = createToken<ISearchAdapter>("SearchAdapter");

function toHit(hit: ApiSearchHit): SearchHit {
	return {
		threadId: hit.thread_id,
		space: { id: hit.space.id, kind: hit.space.kind, name: hit.space.name ?? null },
		title: hit.title,
		state: hit.state,
		lastActivityAt: hit.last_activity_at,
		replyCount: hit.reply_count,
		matchCount: hit.match_count,
		messageId: hit.message_id,
		snippet: hit.snippet,
	};
}

export function createSearchAdapter(client: HubApiClient): ISearchAdapter {
	return {
		async search(query, after, limit, signal) {
			const page = await unwrap(
				client.GET("/search", {
					params: { query: { q: query, limit, ...(after ? { after } : {}) } },
					...(signal ? { signal } : {}),
				}),
			);
			return { hits: page.data.map(toHit), nextCursor: page.next_cursor ?? null };
		},
		async readContext(threadId, messageId, signal) {
			const page = await unwrap(
				client.GET("/threads/{thread_id}", {
					params: {
						path: { thread_id: threadId },
						query: { around: messageId, context: contextAround },
					},
					...(signal ? { signal } : {}),
				}),
			);
			return page.messages.map((message) => ({
				id: message.id,
				author: message.author.display_name,
				body: message.body,
			}));
		},
	};
}
