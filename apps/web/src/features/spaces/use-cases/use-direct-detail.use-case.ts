import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSpaceThreadsRepository } from "../repositories/use-space-threads.repository";
import { toDirectDetailMessages } from "../services/direct-view.mapper";
import { SpacesServiceToken } from "../services/spaces.service";

/** The detail pane of the "New conversation" view: the latest messages of the conversation you have with the highlighted one. */
export function useDirectDetail(detail: Readonly<Record<string, string>> | undefined) {
	const service = useInjected(SpacesServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const conversationId = detail?.conversationId ?? "";
	const threads = useSpaceThreadsRepository(conversationId === "" ? null : conversationId);
	const status = useLoadStatusRepository(scope, "conversation");

	useEffect(() => {
		if (conversationId !== "") {
			void scopes.track(scope, "conversation", () => service.loadConversation(conversationId));
		}
	}, [service, scopes, scope, conversationId]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const roots = [...threads]
		.sort((a, b) => a.lastActivityAt.localeCompare(b.lastActivityAt))
		.map((thread) => thread.root);
	return {
		viewModel: {
			none: conversationId === "",
			failed: conversationId !== "" && status === "failed",
			loading: conversationId !== "" && status === "loading" && roots.length === 0,
			messages: toDirectDetailMessages(roots),
		},
	};
}
