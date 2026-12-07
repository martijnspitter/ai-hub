import { defineCommandView } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { searchActions } from "./actions/search.action";
import { createSearchAdapter, SearchAdapterToken } from "./adapters/search.adapter";
import {
	createReadSearchContextHandler,
	ReadSearchContextCommand,
} from "./commands/read-search-context.command";
import { createSearchHandler, SearchCommand } from "./commands/search.command";
import { SearchService, SearchServiceToken } from "./services/search.service";
import { searchReducer } from "./store/search.slice";
import { useSearchCommandView } from "./use-cases/use-search-command-view.use-case";
import { SearchDetailView } from "./views/search-detail.view";

/**
 * Search as a view of the command centre (#403): threads from the hub's `search`, the query's operators as chips, a
 * "where" dropdown, and a detail pane with the best matching message. The command centre opens it from "Search messages
 * for …", `/`, `g /` and the `/search?q=` deep link.
 */
export const searchCommandView = defineCommandView({
	id: "search",
	title: "commandCentre.view.search",
	placeholder: "search.placeholder",
	source: "remote",
	accessory: { label: "search.where.label", defaultOption: "all" },
	Detail: SearchDetailView,
	states: {
		idle: {
			title: "search.idle",
			help: [
				"search.help.words",
				"search.help.in",
				"search.help.from",
				"search.help.dates",
				"search.help.is",
			],
		},
		empty: "search.empty",
		loading: "search.loading",
		failed: "search.failed",
	},
	useItems: useSearchCommandView,
});

/** Wires search (the command centre's search view and its message results) into the app container and bus. */
function registerSearchFeature(container: Container, bus: CommandBus): void {
	container
		.register(SearchAdapterToken, (c) => createSearchAdapter(c.resolve(HubApiClientToken)))
		.register(
			SearchServiceToken,
			(c) => new SearchService(c.resolve(CommandBusToken), c.resolve(ViewScopeServiceToken)),
		);
	bus
		.register(SearchCommand, createSearchHandler(container.resolve(SearchAdapterToken)))
		.register(
			ReadSearchContextCommand,
			createReadSearchContextHandler(container.resolve(SearchAdapterToken)),
		);
}

/** The feature, as `app/features.ts` lists it. */
export const searchFeature = defineFeature({
	name: "search",
	reducers: { search: searchReducer },
	actions: [...searchActions],
	commandViews: [searchCommandView],
	register: ({ container, bus }) => registerSearchFeature(container, bus),
});
