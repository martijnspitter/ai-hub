import { describe, expect, it } from "vitest";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import { loginProvidersReceived, selectSession, sessionReducer } from "../session.slice";

const bootstrapExample: HubBootstrap = {
	me: {
		user: {
			id: "usr_anna",
			handle: "anna",
			display_name: "Anna",
			email: "anna@acme.test",
			role: "admin",
			created_at: "2026-12-01T10:00:00Z",
		},
		agent: {
			id: "agt_anna",
			kind: "personal",
			handle: "anna/agent",
			display_name: "Anna's agent",
			created_at: "2026-12-01T10:00:00Z",
		},
		acting_as: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
	},
	channels: [],
	seq: 42,
	inbox_pending: 0,
};

describe("session slice", () => {
	it("is unknown until bootstrap answers", () => {
		expect(sessionReducer(undefined, { type: "init" })).toEqual({
			status: "unknown",
			me: null,
			providers: null,
		});
	});

	it("signs in with the bootstrap snapshot and out again", () => {
		const signedIn = sessionReducer(undefined, bootstrapReceived(bootstrapExample));
		expect(selectSession({ session: signedIn })).toEqual({
			status: "signedIn",
			me: bootstrapExample.me,
			providers: null,
		});

		expect(sessionReducer(signedIn, signedOut())).toEqual({
			status: "signedOut",
			me: null,
			providers: null,
		});
	});

	it("keeps the login providers when signing out: they describe the hub, not the session", () => {
		const loaded = sessionReducer(undefined, loginProvidersReceived(["dev", "google"]));
		expect(loaded.providers).toEqual(["dev", "google"]);
		expect(sessionReducer(loaded, signedOut()).providers).toEqual(["dev", "google"]);
	});
});
