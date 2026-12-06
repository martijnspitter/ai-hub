import { useParams, useRouterState } from "@tanstack/react-router";
import { useEffect, useId } from "react";
import { emptyActionContext } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useConnectionStatusRepository } from "@/core/repositories/use-connection-status.repository";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { usePickerRepository } from "@/core/repositories/use-picker.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useInboxCountRepository } from "@/features/inbox";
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
	const { narrow, drawerOpen } = useLayoutRepository();
	const inboxCount = useInboxCountRepository();
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { threadId } = useParams({ strict: false });
	const pathname = useRouterState({ select: (state) => state.location.pathname });
	// On a narrow screen the sidebar is a drawer: "Open navigation" (`g m`) is an action there, and choosing a page
	// (the path changes) closes it again.
	useEffect(() => {
		void actions.publish(scope, narrow ? ["narrow"] : [], {});
		return () => void scopes.end(scope);
	}, [actions, scopes, scope, narrow]);
	useEffect(() => {
		if (pathname !== "") {
			void actions.runById("drawer.close", emptyActionContext);
		}
	}, [actions, pathname]);
	return {
		viewModel: {
			narrow,
			drawerOpen,
			inboxCount,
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
			onOpenDrawer: () => void actions.runById("drawer.open", context),
			onCloseDrawer: () => void actions.runById("drawer.close", emptyActionContext),
			onOpenKeyboardHelp: () => void actions.runById("keyboardHelp.open", context),
		},
	};
}
