import { useEffect, useId } from "react";
import { useSidebarSelection } from "@/core/actions/use-sidebar-selection";
import { useInjected } from "@/core/di/use-injected";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useShownThreadsRepository } from "../repositories/use-channel-threads.repository";
import { type SidebarSpace, toSidebarRows } from "../services/sidebar-rows.mapper";

/**
 * The keyboard selection of the sidebar's conversations (#553): `j`/`k` move through the starred spaces, the direct conversations and the
 * channels with the threads unfolded under them, while one of the rows has focus. Returns the selected row's id and the
 * handlers (`onSelect` on focus, `onLeave` when focus leaves the sidebar).
 */
export function useSidebarRows(sections: {
	readonly starred: readonly SidebarSpace[];
	readonly direct: readonly SidebarSpace[];
	readonly channels: readonly SidebarSpace[];
}) {
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const threads = useShownThreadsRepository();
	const { folded } = useUiPrefsRepository();
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	return useSidebarSelection(scope, toSidebarRows(sections, threads, folded));
}
