import {
	type HubApiClient,
	HubApiProblem,
	unwrap,
	unwrapNoContent,
} from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { HubBootstrap } from "@/core/store/session";
import type { DevLoginInput, Me } from "../types/session.types";

export interface ISessionAdapter {
	/** The bootstrap snapshot, or null when the browser has no (valid) session. */
	getBootstrap(): Promise<HubBootstrap | null>;
	/** Signs in with dev login; the hub sets the session cookie. */
	createDevSession(input: DevLoginInput): Promise<void>;
	/** Ends the session and clears its cookie. */
	deleteSession(): Promise<void>;
	/** You as the hub knows you now (`get_me`). */
	getMe(): Promise<Me>;
	/** Changes your display name (`set_me`); `version` is the `user.version` you read, sent as `If-Match`. */
	setMe(displayName: string, version: number, key: string): Promise<void>;
}

export const SessionAdapterToken = createToken<ISessionAdapter>("SessionAdapter");

const UNAUTHORIZED = 401;

export function createSessionAdapter(client: HubApiClient): ISessionAdapter {
	return {
		async getBootstrap() {
			try {
				return await unwrap(client.GET("/bootstrap"));
			} catch (error) {
				// Not being signed in is a state, not a failure: the app shows the login screen.
				if (error instanceof HubApiProblem && error.problem.status === UNAUTHORIZED) {
					return null;
				}
				throw error;
			}
		},
		async createDevSession({ email, displayName }) {
			await unwrap(
				client.POST("/auth/dev/session", {
					body: { email, ...(displayName ? { display_name: displayName } : {}) },
				}),
			);
		},
		deleteSession: () => unwrapNoContent(client.DELETE("/auth/session")),
		getMe: () => unwrap(client.GET("/me")),
		async setMe(displayName, version, key) {
			await unwrap(
				client.POST("/me/profile", {
					params: { header: { "If-Match": `"${version}"`, "Idempotency-Key": key } },
					body: { display_name: displayName },
				}),
			);
		},
	};
}
