import { useEffect, useId } from "react";
import type { CommandViewData, CommandViewInput } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useChatChannelsRepository } from "../repositories/use-chat-channels.repository";
import { toChannelsViewData } from "../services/channels-view.mapper";
import { SpacesServiceToken } from "../services/spaces.service";

/**
 * The items of the command centre's channels view (#448): every channel you may see, read when the view opens; the
 * command centre filters them as you type, the accessory narrows them to the ones you are in or not.
 */
export function useChannelsCommandView({ query, accessory }: CommandViewInput): CommandViewData {
	const service = useInjected(SpacesServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const channels = useChatChannelsRepository();
	const status = useRequestStatusRepository(scope, "channels");

	useEffect(() => {
		void scopes.track(scope, "channels", () => service.loadChannels());
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	return toChannelsViewData({
		channels,
		query,
		where: accessory,
		state: status === "failed" ? "failed" : status === "done" ? "ready" : "loading",
	});
}
