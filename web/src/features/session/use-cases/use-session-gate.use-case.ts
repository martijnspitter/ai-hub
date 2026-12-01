import { useCallback, useEffect, useState } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useSessionRepository } from "../repositories/use-session.repository";
import { SessionServiceToken } from "../services/session.service";

export type SessionGateStatus = "loading" | "failed" | "signedOut" | "signedIn";

/** Picks up the browser's session on start: the app when signed in, the login screen when not. */
export function useSessionGate() {
	const service = useInjected(SessionServiceToken);
	const session = useSessionRepository();
	const [failed, setFailed] = useState(false);

	const restore = useCallback(async () => {
		setFailed(false);
		const result = await service.restore();
		setFailed(!result.ok);
	}, [service]);

	useEffect(() => {
		void restore();
	}, [restore]);

	let status: SessionGateStatus;
	if (session.status === "unknown") {
		status = failed ? "failed" : "loading";
	} else {
		status = session.status;
	}
	return { viewModel: { status }, handlers: { onRetry: restore } };
}
