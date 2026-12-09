import { useEffect, useId, useMemo } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { toReferenceStates } from "@/features/references";
import type { ReferenceStates } from "@/shared/ui/reference-link";
import { useThreadOverviewRepository } from "../repositories/use-thread-overview.repository";
import {
	overviewDebounceMs,
	ThreadOverviewServiceToken,
} from "../services/thread-overview.service";
import { ACTIVITY_PAGE } from "../types/overview.types";

/**
 * The state of the thread's pull requests and issues the hub knows (#636), as the Overview last read it and as
 * `thread.linked_item_changed` kept it: the pills beside their links in the thread's messages. Without an Overview yet
 * (the panel isn't shown, say below `xl`) it reads one after a short pause, which the panel's own read cancels. Empty
 * for a reference whose state is unknown, so with no connection the links stay as they are.
 */
export function useThreadReferenceStates(threadId: string): ReferenceStates {
	const service = useInjected(ThreadOverviewServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const overview = useThreadOverviewRepository(threadId);
	const read = overview !== undefined;
	useEffect(() => {
		if (read) {
			return;
		}
		const wait = setTimeout(
			() => void service.loadOverview(scope, threadId, ACTIVITY_PAGE),
			overviewDebounceMs,
		);
		return () => clearTimeout(wait);
	}, [service, scope, threadId, read]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	return useMemo(() => toReferenceStates(overview?.references ?? []), [overview]);
}
