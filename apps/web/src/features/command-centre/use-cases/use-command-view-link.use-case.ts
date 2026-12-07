import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";

/**
 * A route that is a deep link into a command view (`/search?q=…`, #403): when it is shown, or its text changes, it runs
 * `commandCentre.open` with the view and the query, as a keybinding would.
 */
export function useCommandViewLink(view: string, query: string) {
	const actions = useInjected(ActionServiceToken);
	useEffect(() => {
		void actions.runById("commandCentre.open", contextOf({ view, query }));
	}, [actions, view, query]);
}
