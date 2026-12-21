import { useEffect, useId, useMemo } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { toReferenceStates } from "@/features/references";
import type { ReferenceStates } from "@/shared/ui/reference-link";
import {
	useOverviewRevisionRepository,
	useThreadOverviewRepository,
} from "../repositories/use-thread-overview.repository";
import {
	overviewDebounceMs,
	ThreadOverviewServiceToken,
} from "../services/thread-overview.service";

/**
 * The state of the thread's pull requests and issues the hub knows (#636), as the Overview last read it and as
 * `thread.linked_item_changed` kept it: the tags of their links in the thread's messages. Without an Overview yet
 * (the panel isn't shown, say below `xl`) it reads one after a short pause, which the panel's own read cancels. Empty
 * for a reference whose state is unknown, so with no connection the links stay as they are. A commit's tag (#850) is
 * there as soon as the hub lists it and gets its title when the hub opens its diff (`artifact.posted`): while a commit
 * of the thread has no title yet, an event that can change the Overview reads it again after a pause (the panel, when it
 * is shown, reads on every such event itself).
 */
export function useThreadReferenceStates(threadId: string): ReferenceStates {
	const service = useInjected(ThreadOverviewServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const overview = useThreadOverviewRepository(threadId);
	const read = overview !== undefined;
	const revision = useOverviewRevisionRepository(threadId);
	const untitledCommit = overview?.references.some((r) => r.kind === "commit" && !r.title) ?? false;
	useEffect(() => {
		if (read) {
			// An event that can change the Overview (`revision`) since, and a commit still waiting for its title: read again
			// after a pause.
			if (revision > 0 && untitledCommit) {
				service.loadOverviewSoon(scope, threadId);
			}
			return;
		}
		const wait = setTimeout(() => void service.loadOverview(scope, threadId), overviewDebounceMs);
		return () => clearTimeout(wait);
	}, [service, scope, threadId, read, revision, untitledCommit]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	return useMemo(() => toReferenceStates(overview?.references ?? []), [overview]);
}
