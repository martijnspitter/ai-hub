import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";

/**
 * An open thread tells the action system it is on screen (`Esc` closes it, `[` hides the list), with where closing
 * it goes and the scope the list is hidden by. It ends with the thread.
 */
export function useThreadActions(closePath: string, listScope: string) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();

	useEffect(() => {
		void actions.publish(scope, ["thread"], { closePath, listScope });
	}, [actions, scope, closePath, listScope]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
}
