import { defineReadCommand } from "@/core/commands/read-command";
import type { ISearchAdapter } from "../adapters/search.adapter";
import { searchContextLoaded } from "../store/search.slice";
import type { SearchContextRequest } from "../types/search.types";

/**
 * Reads the messages around a hit for the search view's detail pane (`get_thread` with `around`), kept for the view scope
 * that asked. Named apart from the channels feature's `get_thread`, which seeds a whole thread view.
 */
export const ReadSearchContextCommand = defineReadCommand({
	type: "get_thread_around",
	read: (a: ISearchAdapter, { threadId, messageId, signal }: SearchContextRequest) =>
		a.readContext(threadId, messageId, signal),
	store: (messages, { scope, threadId, messageId }) =>
		searchContextLoaded({ scope, context: { threadId, messageId, messages } }),
});
