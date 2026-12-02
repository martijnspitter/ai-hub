import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { LoginProvider } from "../types/session.types";

export interface ILoginAdapter {
	/** The ways this hub lets people sign in (`list_login_providers`). */
	listLoginProviders(): Promise<readonly LoginProvider[]>;
	/**
	 * Why the last Google sign-in failed: the problem code the hub sent the browser back with (`/?login_error=<code>`),
	 * or null. Read once: it is removed from the address bar, so reloading doesn't show it again.
	 */
	takeLoginError(): string | null;
}

export const LoginAdapterToken = createToken<ILoginAdapter>("LoginAdapter");

/** The part of the browser's `window` the adapter uses. */
export interface BrowserLocation {
	readonly location: Pick<Location, "href">;
	readonly history: Pick<History, "replaceState" | "state">;
}

const LOGIN_ERROR_PARAM = "login_error";

export function createLoginAdapter(
	client: HubApiClient,
	browser: BrowserLocation | null = defaultBrowser(),
): ILoginAdapter {
	return {
		async listLoginProviders() {
			const { data } = await unwrap(client.GET("/auth/providers"));
			return data;
		},
		takeLoginError() {
			if (!browser) {
				return null;
			}
			const url = new URL(browser.location.href);
			const code = url.searchParams.get(LOGIN_ERROR_PARAM);
			if (!code) {
				return null;
			}
			url.searchParams.delete(LOGIN_ERROR_PARAM);
			browser.history.replaceState(browser.history.state, "", url.pathname + url.search + url.hash);
			return code;
		},
	};
}

function defaultBrowser(): BrowserLocation | null {
	return typeof window === "undefined" ? null : window;
}
