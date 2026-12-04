import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useSidebarPrefsRepository } from "@/core/repositories/use-sidebar-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { SidebarServiceToken } from "@/core/services/sidebar.service";

/**
 * The star in a chat's header: starred spaces stay in the sidebar (docs/design/05, C's rule). Local to this browser.
 * `label` is what the space is called ("#dev").
 */
export function useSpaceStar(spaceId: string, label: string) {
	const sidebar = useInjected(SidebarServiceToken);
	const actions = useInjected(ActionServiceToken);
	const prefs = useSidebarPrefsRepository();
	const starred = prefs.starred.includes(spaceId);

	useEffect(() => {
		void sidebar.loadPrefs();
	}, [sidebar]);

	return {
		viewModel: {
			starred,
			label: translate(starred ? "nav.unstar" : "nav.star", { name: label }),
		},
		handlers: {
			onToggle: () => void actions.runById("sidebar.toggleStar", contextOf({ spaceId })),
		},
	};
}
