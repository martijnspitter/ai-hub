import { useEffect, useId } from "react";
import { ActionRegistryToken } from "@/core/actions/action-registry";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useConversationsRepository } from "@/features/chat";
import {
	SearchServiceToken,
	toSearchPreviews,
	toSearchState,
	useSearchResultsRepository,
} from "@/features/search";
import { isMacPlatform } from "@/shared/lib/platform";
import { useCommandCentreRepository } from "../repositories/use-command-centre.repository";
import { usePlacesRepository } from "../repositories/use-places.repository";
import { toCommandCentreGroups } from "../services/command-centre.mapper";
import { CommandCentreServiceToken } from "../services/command-centre.service";
import { toPlaces } from "../services/places.mapper";

/**
 * The command centre (`⌘K`): search over the actions that can run now and the places to go to, with recent and
 * suggested items when nothing is typed, and under them the messages the hub finds for the query (read after a
 * pause in typing, cancelled by the next key). Running an item creates its command and runs it on the bus.
 */
export function useCommandCentre() {
	const service = useInjected(CommandCentreServiceToken);
	const search = useInjected(SearchServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const registry = useInjected(ActionRegistryToken);
	const context = useActionContextRepository();
	const { panel, query, recents } = useCommandCentreRepository();
	const open = panel === "search";
	const places = usePlacesRepository();
	const found = useSearchResultsRepository(scope);
	const searchStatus = useRequestStatusRepository(scope, "search");
	const { self } = useConversationsRepository();

	// Typing waits for a pause, then reads; closing, or the next key, cancels (an empty search only cancels).
	useEffect(() => {
		search.loadResultsSoon(scope, open ? query : "");
		return () => search.loadResultsSoon(scope, "");
	}, [search, scope, open, query]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			open,
			query,
			label: translate("commandCentre.label"),
			// Nothing to compute while it is closed.
			groups: open
				? toCommandCentreGroups({
						actions: registry.available(context),
						sequenceOf: (id) => registry.sequenceOf(id),
						places: toPlaces(places),
						recents,
						query,
						mac: isMacPlatform(),
						messages: {
							state: toSearchState(found, searchStatus, query),
							hits: toSearchPreviews(found, query, self?.id ?? null),
						},
					})
				: [],
		},
		handlers: {
			onOpenChange: (next: boolean) => void service.change({ panel: next ? "search" : null }),
			onQueryChange: (next: string) => void service.change({ query: next }),
			onRun: (itemId: string) => void service.run(itemId, context),
		},
	};
}
