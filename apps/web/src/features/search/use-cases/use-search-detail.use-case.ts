import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSearchContextRepository } from "../repositories/use-search.repository";
import { toSearchContextViewModel } from "../services/search.mapper";
import { SearchServiceToken } from "../services/search.service";

/**
 * The detail pane of the search view: the best matching message of the highlighted thread with one message before and
 * after it, read when the highlight moves to another thread.
 */
export function useSearchDetail(detail: Readonly<Record<string, string>> | undefined) {
	const service = useInjected(SearchServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const context = useSearchContextRepository(scope);
	const status = useRequestStatusRepository(scope, "context");
	const threadId = detail?.threadId ?? "";
	const messageId = detail?.messageId ?? "";

	useEffect(() => {
		if (threadId !== "" && messageId !== "") {
			void service.loadContext(scope, threadId, messageId);
		}
	}, [service, scope, threadId, messageId]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const model = toSearchContextViewModel(context, threadId, messageId, detail?.snippet ?? "");
	return {
		viewModel: {
			...model,
			failed: status === "failed",
			loading: model.match === null && status !== "failed",
		},
	};
}
