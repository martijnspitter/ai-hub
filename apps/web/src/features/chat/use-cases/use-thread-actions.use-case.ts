import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import type { ThreadMoves } from "../types/thread.types";

/**
 * An open thread tells the action system it is on screen (`Esc` closes it, `[` hides the list, `j`/`k`/`g g`/`G` move
 * through it), with where closing it goes, the scope the list is hidden by and where the moves go. It ends with the
 * thread.
 */
export function useThreadActions(closePath: string, listScope: string, moves: ThreadMoves) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { previousPath, nextPath, firstPath, lastPath } = moves;

	useEffect(() => {
		void actions.publish(scope, ["thread"], {
			closePath,
			listScope,
			previousPath,
			nextPath,
			firstPath,
			lastPath,
		});
	}, [actions, scope, closePath, listScope, previousPath, nextPath, firstPath, lastPath]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
}
