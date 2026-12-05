import { ActionRegistryToken } from "@/core/actions/action-registry";
import { useInjected } from "@/core/di/use-injected";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { usePickerRepository } from "@/core/repositories/use-picker.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { useCommandCentreRepository } from "../repositories/use-command-centre.repository";

/**
 * The keybindings: each key press reaches the registry, which says whether the keys so far run an action, start a
 * longer binding or mean nothing; a match runs its action like any button does. While an overlay is open only the
 * actions that say so (`⌘K`) run; while a picker is open only the list's own (`j`/`k`, `enter`).
 */
export function useKeyboard() {
	const registry = useInjected(ActionRegistryToken);
	const actions = useInjected(ActionServiceToken);
	const context = useActionContextRepository();
	const { panel } = useCommandCentreRepository();
	const picker = usePickerRepository();

	return {
		handlers: {
			onSequence: (sequence: readonly string[], typing: boolean) => {
				const result = registry.resolve(sequence, context, typing || panel !== null);
				// A picker (the sidebar's "New" and "+") is a modal list: the page's keys wait, `j`/`k` move its rows.
				if (picker !== null && result.kind === "match" && result.action.where !== "list") {
					return "none";
				}
				if (result.kind === "match") {
					void actions.run(result.action, context);
				}
				return result.kind;
			},
		},
	};
}
