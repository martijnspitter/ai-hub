import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useWorkChangesRepository,
	useWorkStatusRepository,
} from "../repositories/use-work.repository";
import type { StopViewState } from "../services/work.mapper";
import { WorkServiceToken } from "../services/work.service";
import type { WorkStatus } from "../types/work.types";

/**
 * The work in progress for a stop view (#450): what the work store holds, read once when the view opens when it is
 * empty and again after an event that changes the work (no polling). Leaving the view ends the scope.
 */
export function useWorkForStopView(): { status: WorkStatus | null; state: StopViewState } {
	const service = useInjected(WorkServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const status = useWorkStatusRepository();
	const changes = useWorkChangesRepository();
	const load = useRequestStatusRepository(scope, "work");

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event that changes the work (changes) reads it again
	useEffect(() => {
		void scopes.track(scope, "work", () => service.loadStatus());
	}, [scopes, scope, service, changes]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return { status, state: load === "failed" ? "failed" : load === "done" ? "ready" : "loading" };
}
