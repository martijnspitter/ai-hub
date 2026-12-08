import { defineReadCommand } from "@/core/commands/read-command";
import type { ISearchAdapter } from "../adapters/search.adapter";
import { searchLoaded } from "../store/search.slice";
import type { SearchRequest } from "../types/search.types";

/** operationId `search`: a page of threads that match, kept for the view scope that asked. */
export const SearchCommand = defineReadCommand({
	type: "search",
	read: (a: ISearchAdapter, { query, after, limit, signal }: SearchRequest) =>
		a.search(query, after, limit, signal),
	store: (page, { scope, query, after }) =>
		searchLoaded({
			scope,
			query,
			hits: page.hits,
			nextCursor: page.nextCursor,
			append: after !== null,
		}),
});
