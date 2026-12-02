import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSessionRepository } from "../repositories/use-session.repository";
import { SessionServiceToken } from "../services/session.service";

/** Where "Sign in with Google" goes: the hub redirects the browser to Google and back (start_google_login). */
const GOOGLE_SIGN_IN_URL = "/v1/auth/google/start";

export type LoginStatus = "loading" | "failed" | "ready";

/** The login screen: the sign-in options this hub offers (ADR-0011), and why the last Google sign-in failed. */
export function useLogin() {
	const service = useInjected(SessionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { providers } = useSessionRepository();
	const options = useLoadStatusRepository(scope, "options");

	useEffect(() => {
		void scopes.track(scope, "options", () => service.loadLoginOptions());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	let status: LoginStatus = "ready";
	if (providers === null) {
		status = options === "failed" ? "failed" : "loading";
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
		handlers: {
			onRetry: () => void scopes.track(scope, "options", () => service.loadLoginOptions()),
		},
	};
}
