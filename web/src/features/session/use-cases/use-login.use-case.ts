import { useCallback, useEffect, useState } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useSessionRepository } from "../repositories/use-session.repository";
import { SessionServiceToken } from "../services/session.service";

/** Where "Sign in with Google" goes: the hub redirects the browser to Google and back (start_google_login). */
const GOOGLE_SIGN_IN_URL = "/v1/auth/google/start";

export type LoginStatus = "loading" | "failed" | "ready";

/** The login screen: the sign-in options this hub offers (ADR-0011), and why the last Google sign-in failed. */
export function useLogin() {
	const service = useInjected(SessionServiceToken);
	const { providers } = useSessionRepository();
	const [failed, setFailed] = useState(false);

	const load = useCallback(async () => {
		setFailed(false);
		const result = await service.loadLoginOptions();
		setFailed(!result.ok);
	}, [service]);

	useEffect(() => {
		void load();
	}, [load]);

	let status: LoginStatus = "ready";
	if (providers === null) {
		status = failed ? "failed" : "loading";
	}
	const google = providers?.includes("google") ?? false;
	const dev = providers?.includes("dev") ?? false;
	return {
		viewModel: {
			status,
			google,
			googleSignInUrl: GOOGLE_SIGN_IN_URL,
			dev,
			both: google && dev,
			none: status === "ready" && !google && !dev,
		},
		handlers: { onRetry: load },
	};
}
