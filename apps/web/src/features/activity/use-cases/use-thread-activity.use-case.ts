import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useNow } from "@/shared/lib/use-now";
import { useThreadActivityRepository } from "../repositories/use-thread-activity.repository";
import { ActivityServiceToken } from "../services/activity.service";
import { toActivityIndicator } from "../services/activity-indicator.mapper";

/** How often a queued line is read against the clock; its minutes move slowly. */
const CLOCK_TICK_MS = 5000;

/**
 * What agents are doing in a thread, under its last message (#279): read once when the thread opens, then kept by
 * `thread.agent_activity_changed` events from the stream, so nothing polls. The hub says it only for threads you can
 * read.
 */
export function useThreadActivity(threadId: string, myMessageIds: ReadonlySet<string>) {
	const service = useInjected(ActivityServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const activities = useThreadActivityRepository(threadId);

	useEffect(() => {
		void scopes.track(scope, "activity", () => service.loadActivity(threadId));
	}, [scopes, scope, service, threadId]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	// A wake nobody picked up says so by the clock (#332): while an agent is queued the line is read again every few
	// seconds. Nothing ticks otherwise.
	const waiting = activities.some((a) => a.state === "queued");
	const now = useNow(waiting, CLOCK_TICK_MS);

	return { viewModel: toActivityIndicator(activities, { myMessageIds, now }) };
}
