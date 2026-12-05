import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";

/**
 * A channel's thread list tells the action system it is on screen: `togglePath` is where the "Archived" filter takes
 * you (#287), the archived threads or back to the live ones. It ends with the view.
 */
export function useChannelActions(channel: string, archived: boolean) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const togglePath = archived ? paths.channel(channel) : paths.channelArchived(channel);

	useEffect(() => {
		void actions.publish(scope, ["channel"], { togglePath });
	}, [actions, scope, togglePath]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
}
