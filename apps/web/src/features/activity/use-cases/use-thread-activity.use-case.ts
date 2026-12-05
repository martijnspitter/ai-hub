import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useThreadActivityRepository } from "../repositories/use-thread-activity.repository";
import { ActivityServiceToken } from "../services/activity.service";
import { toActivityIndicator } from "../services/activity-indicator.mapper";

/**
 * What agents are doing in a thread, under its last message (#279): read once when the thread opens, then kept by
 * `thread.agent_activity_changed` events from the stream, so nothing polls. The hub says it only for threads you can
 * read.
 */
export function useThreadActivity(threadId: string) {
	const service = useInjected(ActivityServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const activities = useThreadActivityRepository(threadId);

	useEffect(() => {
		void scopes.track(scope, "activity", () => service.loadActivity(threadId));
	}, [scopes, scope, service, threadId]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return { viewModel: toActivityIndicator(activities) };
}
