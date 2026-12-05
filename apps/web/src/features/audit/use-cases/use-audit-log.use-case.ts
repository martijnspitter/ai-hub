import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useAuditRepository } from "../repositories/use-audit.repository";
import { allKinds, auditEntryViewModel, kindOptions } from "../services/audit.mapper";
import { AuditServiceToken } from "../services/audit.service";

/**
 * The admin audit log (Settings → Hub, #326): the newest entries, a filter by kind and "Load more" for the next page.
 * The hub decides who may read it; a refusal shows as a failed read.
 */
export function useAuditLog() {
	const service = useInjected(AuditServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const audit = useAuditRepository();
	const load = useLoadStatusRepository(scope, "audit");
	const more = useRequestStatusRepository(scope, "more");

	// biome-ignore lint/correctness/useExhaustiveDependencies: opening the page reads the first page of the filter kept
	useEffect(() => {
		void scopes.track(scope, "audit", () => service.loadAuditLog(audit.type, null));
	}, [scopes, scope, service]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			status: load,
			kind: audit.type ?? allKinds,
			kinds: kindOptions(audit.seenTypes),
			entries: audit.entries.map(auditEntryViewModel),
			hasMore: audit.nextCursor !== null,
			loadingMore: more === "pending",
			moreFailed: more === "failed",
		},
		handlers: {
			onKind: (kind: string) =>
				void scopes.track(scope, "audit", () =>
					service.loadAuditLog(kind === allKinds ? null : kind, null),
				),
			onRetry: () =>
				void scopes.track(scope, "audit", () => service.loadAuditLog(audit.type, null)),
			onMore: () =>
				void scopes.track(scope, "more", () => service.loadAuditLog(audit.type, audit.nextCursor)),
		},
	};
}
