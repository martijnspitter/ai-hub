import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useServiceConnectedRepository } from "@/core/repositories/use-service-connected.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";

/**
 * A channel's thread list tells the action system it is on screen: `togglePath` is where the "Archived" filter takes
 * you (#287), the archived threads or back to the live ones, and the channel with your mute and follow setting for
 * it (#295). It ends with the view.
 */
export function useChannelActions(
	channel: string,
	archived: boolean,
	channelId: string,
	channelNotify: string,
	channelRepo: string,
) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const linear = useServiceConnectedRepository("linear");
	const togglePath = archived ? paths.channel(channel) : paths.channelArchived(channel);

	useEffect(() => {
		void actions.publish(scope, ["channel"], {
			togglePath,
			channelId,
			channelName: channel,
			channelNotify,
			channelRepo,
			// The org has connected Linear: only then a thread can start from an issue (ADR-0037 decision 15).
			...(linear ? { linearConnected: "true" } : {}),
		});
	}, [actions, scope, togglePath, channelId, channel, channelNotify, channelRepo, linear]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
}
