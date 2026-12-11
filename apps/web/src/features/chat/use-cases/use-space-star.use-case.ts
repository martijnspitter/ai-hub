import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { UiPrefsServiceToken } from "@/core/services/ui-prefs.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";

/**
 * The star in a chat's header: starred spaces sit in the sidebar's Starred section (#655). Local to this browser.
 * `label` is what the space is called ("#dev").
 */
export function useSpaceStar(spaceId: string, label: string) {
	const sidebar = useInjected(UiPrefsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const prefs = useUiPrefsRepository();
	const starred = prefs.starred.includes(spaceId);

	useEffect(() => {
		void sidebar.loadPrefs();
	}, [sidebar]);

	// The open space is in the action context, so `⌘K` offers "Star or unstar this space" in a channel or conversation (#655).
	useEffect(() => {
		void actions.publish(scope, ["space"], { spaceId });
	}, [actions, scope, spaceId]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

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
