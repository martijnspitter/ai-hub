import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import {
	useIsAdminRepository,
	useSettingsReturnRepository,
} from "../repositories/use-settings.repository";
import { toSettingsNav } from "../services/settings.mapper";

/**
 * The settings sidebar (#283): it replaces the app's sidebar while Settings is open. It tells the action system
 * Settings is on screen and where "Back to app" leads (`Esc` runs `settings.back`). Admin-only groups are left out
 * for everyone else.
 */
export function useSettingsSidebar() {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const isAdmin = useIsAdminRepository();
	const returnTo = useSettingsReturnRepository() ?? "/";

	usePlace("settings");
	useEffect(() => {
		void actions.publish(scope, ["settings"], { returnTo });
	}, [actions, scope, returnTo]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			groups: toSettingsNav(isAdmin),
			backKeys: formatBinding("escape", isMacPlatform()),
		},
		handlers: {
			onBack: () =>
				void actions.runById("settings.back", { contexts: ["settings"], data: { returnTo } }),
			onOpen: (path: string) => void actions.runById("nav.open", contextOf({ path })),
		},
	};
}
