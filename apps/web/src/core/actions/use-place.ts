import { useEffect, useId } from "react";
import { useInjected } from "../di/use-injected";
import { ActionServiceToken } from "../services/action.service";
import { ViewScopeServiceToken } from "../services/view-scope.service";
import { type ActionPlace, parentPlaceKey, placeKey } from "./action-groups";

/**
 * A page tells the action system which place it is (`thread`, `channel`, `inbox`…), with the ids the place's actions
 * need, and the place around it when there is one (a thread inside a channel). The command centre lists that place's
 * actions first. Null publishes nothing. It ends with the view.
 */
export function usePlace(
	place: ActionPlace | null,
	ids: Readonly<Record<string, string>> = {},
	parent: ActionPlace | null = null,
) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const idsKey = JSON.stringify(ids);

	// biome-ignore lint/correctness/useExhaustiveDependencies: `idsKey` stands for `ids`
	useEffect(() => {
		if (place === null) {
			void scopes.end(scope);
			return;
		}
		void actions.publish(scope, [], {
			...ids,
			[placeKey]: place,
			...(parent ? { [parentPlaceKey]: parent } : {}),
		});
	}, [actions, scopes, scope, place, parent, idsKey]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
}
