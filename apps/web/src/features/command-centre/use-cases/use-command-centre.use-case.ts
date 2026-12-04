import { ActionRegistryToken } from "@/core/actions/action-registry";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { isMacPlatform } from "@/shared/lib/platform";
import { useCommandCentreRepository } from "../repositories/use-command-centre.repository";
import { usePlacesRepository } from "../repositories/use-places.repository";
import { toCommandCentreGroups } from "../services/command-centre.mapper";
import { CommandCentreServiceToken } from "../services/command-centre.service";
import { toPlaces } from "../services/places.mapper";

/**
 * The command centre (`⌘K`): search over the actions that can run now and the places to go to, with recent and
 * suggested items when nothing is typed. Running an item creates its command and runs it on the bus.
 */
export function useCommandCentre() {
	const service = useInjected(CommandCentreServiceToken);
	const registry = useInjected(ActionRegistryToken);
	const context = useActionContextRepository();
	const { panel, query, recents } = useCommandCentreRepository();
	const open = panel === "search";
	const places = usePlacesRepository();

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
