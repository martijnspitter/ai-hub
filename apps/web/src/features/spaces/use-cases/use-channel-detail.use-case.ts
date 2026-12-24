import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSpaceThreadsRepository } from "../repositories/use-space-threads.repository";
import { toChannelDetailMessages } from "../services/channels-view.mapper";
import { SpacesServiceToken } from "../services/spaces.service";

/** The detail pane of the channels view: the topic and the roots of the latest threads of the highlighted channel. */
export function useChannelDetail(detail: Readonly<Record<string, string>> | undefined) {
	const service = useInjected(SpacesServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const create = detail?.create === "true";
	const channel = detail?.channel ?? "";
	const channelId = create || channel === "" ? "" : (detail?.channelId ?? "");
	const threads = useSpaceThreadsRepository(channelId === "" ? null : channelId);
	const status = useLoadStatusRepository(scope, "channel");

	useEffect(() => {
		if (channelId !== "") {
			void scopes.track(scope, "channel", () => service.loadChannel(channel));
		}
	}, [service, scopes, scope, channelId, channel]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const roots = threads.map((thread) => thread.root);
	return {
		viewModel: {
			create,
			topic: detail?.topic ?? "",
			failed: channelId !== "" && status === "failed",
			loading: channelId !== "" && status === "loading" && roots.length === 0,
			messages: toChannelDetailMessages(roots),
		},
	};
}
