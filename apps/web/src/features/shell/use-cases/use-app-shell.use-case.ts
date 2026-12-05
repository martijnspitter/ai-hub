import { useParams, useRouterState } from "@tanstack/react-router";
import { useInjected } from "@/core/di/use-injected";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useConnectionStatusRepository } from "@/core/repositories/use-connection-status.repository";
import { usePickerRepository } from "@/core/repositories/use-picker.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import { toConnectionViewModel, toNavPlaceViewModels } from "../services/shell.mapper";

/**
 * The app's frame: the sidebar's navigation (or the settings sidebar's, while Settings is open) and the event
 * stream's status. An open thread gets the page to itself:
 * no padding around it, and below `lg` the sidebar steps aside (#159).
 */
export function useAppShell() {
	const actions = useInjected(ActionServiceToken);
	const context = useActionContextRepository();
	const status = useConnectionStatusRepository();
	const picker = usePickerRepository();
	const { threadId } = useParams({ strict: false });
	const pathname = useRouterState({ select: (state) => state.location.pathname });
	return {
		viewModel: {
			// Settings are their own place (#283): the whole sidebar is swapped, not hidden.
			settingsOpen: pathname === "/settings" || pathname.startsWith("/settings/"),
			threadOpen: threadId !== undefined,
			// The sidebar's "New" and "+" dialogs mount only while open, so their lists never compete with the page's.
			picker,
			places: toNavPlaceViewModels(),
			commandCentreKeys: formatBinding("mod+k", isMacPlatform()),
			connection: toConnectionViewModel(status),
		},
		// The sidebar's buttons run the same actions as the keys: through the registry, on the command bus.
		handlers: {
			onOpenCommandCentre: () => void actions.runById("commandCentre.open", context),
			onOpenKeyboardHelp: () => void actions.runById("keyboardHelp.open", context),
		},
	};
}
