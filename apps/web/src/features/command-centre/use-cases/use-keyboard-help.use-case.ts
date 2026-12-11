import { placesOf } from "@/core/actions/action-groups";
import { ActionRegistryToken } from "@/core/actions/action-registry";
import { useInjected } from "@/core/di/use-injected";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { isMacPlatform } from "@/shared/lib/platform";
import { useCommandCentreRepository } from "../repositories/use-command-centre.repository";
import { CommandCentreServiceToken } from "../services/command-centre.service";
import { toKeyboardHelpSections } from "../services/keyboard-help.mapper";

/** The keyboard help (`?`): every registered action and its keys. */
export function useKeyboardHelp() {
	const service = useInjected(CommandCentreServiceToken);
	const registry = useInjected(ActionRegistryToken);
	const { panel } = useCommandCentreRepository();
	const context = useActionContextRepository();
	const open = panel === "help";
	return {
		viewModel: {
			open,
			sections: open
				? toKeyboardHelpSections(
						registry.all(),
						(id) => registry.sequenceOf(id),
						isMacPlatform(),
						placesOf(context.data).place,
					)
				: [],
		},
		handlers: {
			onOpenChange: (next: boolean) => void service.change({ panel: next ? "help" : null }),
		},
	};
}
