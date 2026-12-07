import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { ISearchAdapter } from "../adapters/search.adapter";
import { searchContextLoaded } from "../store/search.slice";
import type { SearchContextRequest } from "../types/search.types";

/**
 * Reads the messages around a hit for the search view's detail pane (`get_thread` with `around`), kept for the view scope
 * that asked. Named apart from the channels feature's `get_thread`, which seeds a whole thread view.
 */
export const ReadSearchContextCommand = defineCommand<SearchContextRequest, void>(
	"get_thread_around",
	"remote",
);

export function createReadSearchContextHandler(
	adapter: ISearchAdapter,
): CommandHandler<ReturnType<typeof ReadSearchContextCommand>> {
	return async (command, { dispatch }) => {
		const { scope, threadId, messageId, signal } = command.payload;
		const messages = await adapter.readContext(threadId, messageId, signal);
		dispatch(searchContextLoaded({ scope, context: { threadId, messageId, messages } }));
	};
}
