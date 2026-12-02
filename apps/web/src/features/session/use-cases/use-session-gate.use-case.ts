import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSessionRepository } from "../repositories/use-session.repository";
import { SessionServiceToken } from "../services/session.service";

export type SessionGateStatus = "loading" | "failed" | "signedOut" | "signedIn";

/** Picks up the browser's session on start: the app when signed in, the login screen when not. */
export function useSessionGate() {
	const service = useInjected(SessionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const session = useSessionRepository();
	const restore = useLoadStatusRepository(scope, "restore");

	useEffect(() => {
		void scopes.track(scope, "restore", () => service.restore());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	let status: SessionGateStatus;
	if (session.status === "unknown") {
		status = restore === "failed" ? "failed" : "loading";
	} else {
		status = session.status;
	}
	return {
		viewModel: { status },
		handlers: { onRetry: () => void scopes.track(scope, "restore", () => service.restore()) },
	};
}
