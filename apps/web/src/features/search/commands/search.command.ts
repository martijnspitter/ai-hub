import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { ISearchAdapter } from "../adapters/search.adapter";
import { searchLoaded } from "../store/search.slice";
import type { SearchRequest } from "../types/search.types";

/** operationId `search`: a page of threads that match, kept for the view scope that asked. */
export const SearchCommand = defineCommand<SearchRequest, void>("search", "remote");

export function createSearchHandler(
	adapter: ISearchAdapter,
): CommandHandler<ReturnType<typeof SearchCommand>> {
	return async (command, { dispatch }) => {
		const { scope, query, after, limit, signal } = command.payload;
		const page = await adapter.search(query, after, limit, signal);
		dispatch(
			searchLoaded({
				scope,
				query,
				hits: page.hits,
				nextCursor: page.nextCursor,
				append: after !== null,
			}),
		);
	};
}
