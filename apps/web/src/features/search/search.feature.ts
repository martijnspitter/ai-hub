import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { createSearchAdapter, SearchAdapterToken } from "./adapters/search.adapter";
import {
	ChangeSearchDraftCommand,
	changeSearchDraftHandler,
} from "./commands/change-search-draft.command";
import { createSearchHandler, SearchCommand } from "./commands/search.command";
import { SearchService, SearchServiceToken } from "./services/search.service";

/** Wires search (the page, and the command centre's message results) into the app container and bus. */
export function registerSearchFeature(container: Container, bus: CommandBus): void {
	container
		.register(SearchAdapterToken, (c) => createSearchAdapter(c.resolve(HubApiClientToken)))
		.register(
			SearchServiceToken,
			(c) => new SearchService(c.resolve(CommandBusToken), c.resolve(ViewScopeServiceToken)),
		);
	bus
		.register(SearchCommand, createSearchHandler(container.resolve(SearchAdapterToken)))
		.register(ChangeSearchDraftCommand, changeSearchDraftHandler);
}
