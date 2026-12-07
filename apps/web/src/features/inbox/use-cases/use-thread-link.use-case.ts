import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useInboxRepository } from "../repositories/use-inbox.repository";
import { InboxServiceToken } from "../services/inbox.service";
import { toThreadLinkPath } from "../services/thread-link.mapper";

/**
 * `/threads/<id>` (what a push notification opens, #427): reads your inbox and channels, then replaces itself with the thread's own
 * page, or with the inbox when no open item names it (or the read failed).
 */
export function useThreadLink(threadId: string) {
	const service = useInjected(InboxServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { items } = useInboxRepository();
	const load = useRequestStatusRepository(scope, "inbox");

	useEffect(() => {
		void scopes.track(scope, "inbox", () => service.loadWithChannels());
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	const settled = load === "done" || load === "failed";
	useEffect(() => {
		if (settled) {
			void actions.runById(
				"nav.open",
				contextOf({ path: toThreadLinkPath(items, threadId), replace: "true" }),
			);
		}
	}, [actions, settled, items, threadId]);

	return { viewModel: { opening: true } };
}
