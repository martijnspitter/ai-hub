import { CommandViewRegistryToken } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useCommandCentreRepository } from "../repositories/use-command-centre.repository";
import { CommandCentreServiceToken } from "../services/command-centre.service";
import { commandCentreInputId } from "../views/command-centre-bar.view";

/**
 * The command centre's frame (`⌘K`): the dialog and which of its bodies is on top, the root list or the view the person
 * drilled into (#403). `Esc` goes back one view and closes at the root; clicking outside closes it whatever the depth.
 */
export function useCommandCentre() {
	const service = useInjected(CommandCentreServiceToken);
	const views = useInjected(CommandViewRegistryToken);
	const { panel, stack } = useCommandCentreRepository();
	const top = stack.at(-1);
	const found = views.get(top?.view ?? "") ?? null;
	// A form view draws its own body (an extension command's arguments); the rest are lists.
	const form = found && "Form" in found ? { Form: found.Form, param: top?.param ?? "" } : null;
	const view = found && !("Form" in found) ? found : null;
	const narrow = useLayoutRepository().narrow;

	return {
		viewModel: {
			open: panel === "search",
			view,
			form,
			// A view with a detail pane makes the window wider; a narrow screen has no pane.
			wide: view?.Detail !== undefined && !narrow,
		},
		handlers: {
			/** Opening focuses the box with the remembered text selected: typing replaces it, `⌫` clears it (#648). */
			initialFocus: (): HTMLElement | null => {
				const input = document.getElementById(commandCentreInputId);
				if (input instanceof HTMLInputElement) {
					input.select();
				}
				return input;
			},
			onOpenChange: (next: boolean, reason: string) =>
				void service.change(
					next ? { panel: "search" } : reason === "escape-key" ? { escape: true } : { panel: null },
				),
		},
	};
}
