import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { UiPrefsServiceToken } from "@/core/services/ui-prefs.service";

/**
 * The star in a chat's header: starred spaces stay in the sidebar (docs/design/05, C's rule). Local to this browser.
 * `label` is what the space is called ("#dev").
 */
export function useSpaceStar(spaceId: string, label: string) {
	const sidebar = useInjected(UiPrefsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const prefs = useUiPrefsRepository();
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
