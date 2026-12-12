import { placesOf } from "@/core/actions/action-groups";
import { ActionRegistryToken } from "@/core/actions/action-registry";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useExtensionCommands } from "@/features/extensions";
import { isMacPlatform } from "@/shared/lib/platform";
import { useCommandCentreRepository } from "../repositories/use-command-centre.repository";
import { usePlacesRepository } from "../repositories/use-places.repository";
import { toCommandCentreGroups } from "../services/command-centre.mapper";
import { CommandCentreServiceToken } from "../services/command-centre.service";
import { toPlaces } from "../services/places.mapper";

/**
 * The root of the command centre (`⌘K`): the actions that can run now and the places to go to, with recent and
 * suggested items when nothing is typed. It never lists search results: while text is typed the list ends with
 * "Search threads and messages for …", a command that pushes the search view. Running an item creates its command and runs it on the bus.
 */
export function useCommandCentreRoot() {
	const service = useInjected(CommandCentreServiceToken);
	const registry = useInjected(ActionRegistryToken);
	const context = useActionContextRepository();
	const { panel, query, recents } = useCommandCentreRepository();
	const open = panel === "search";
	const places = usePlacesRepository();
	// The commands of the linked extensions, read when the command centre is first used and kept by the event stream.
	const { commands } = useExtensionCommands().viewModel;

	return {
		viewModel: {
			query,
			label: translate("commandCentre.label"),
			// Nothing to compute while it is closed.
			groups: open
				? toCommandCentreGroups({
						actions: registry.available(context),
						sequenceOf: (id) => registry.sequenceOf(id),
						places: toPlaces(places),
						commands,
						inThread: context.data.threadId !== undefined,
						recents,
						query,
						mac: isMacPlatform(),
						place: placesOf(context.data),
					})
				: [],
		},
		handlers: {
			onQueryChange: (next: string) => void service.change({ query: next }),
			onRun: (itemId: string) => void service.run(itemId, context),
		},
	};
}
