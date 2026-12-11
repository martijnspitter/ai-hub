import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, meRefreshed, signedOut } from "@/core/store/session";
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
	connected_services: [],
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

describe("session slice names (#402)", () => {
	const event = (type: string, payload: Record<string, unknown>): HubEvent => ({
		seq: 2,
		id: "evt_2",
		type,
		occurred_at: "2026-12-01T10:06:00Z",
		actor: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
		subject: "x",
		payload,
	});
	const signedIn = sessionReducer(undefined, bootstrapReceived(bootstrapExample));
	const me = (state: ReturnType<typeof sessionReducer>) => selectSession({ session: state }).me;

	it("renames you, follows with the derived agent name and counts a version", () => {
		const next = sessionReducer(
			signedIn,
			eventsReceived([
				event("user.profile_updated", { user_id: "usr_anna", display_name: "Chris" }),
			]),
		);
		expect(me(next)?.user).toMatchObject({ display_name: "Chris", version: 2 });
		expect(me(next)?.agent.display_name).toBe("Chris' agent");
		expect(me(next)?.acting_as.display_name).toBe("Chris");
	});

	it("keeps an agent you named, and names it on agent.profile_updated", () => {
		const named = sessionReducer(
			signedIn,
			eventsReceived([
				event("agent.profile_updated", {
					agent_id: "agt_anna",
					display_name: "Ziggy",
					name: "Ziggy",
				}),
			]),
		);
		expect(me(named)?.agent).toMatchObject({ display_name: "Ziggy", custom_name: "Ziggy" });
		const renamed = sessionReducer(
			named,
			eventsReceived([
				event("user.profile_updated", { user_id: "usr_anna", display_name: "Chris" }),
			]),
		);
		expect(me(renamed)?.agent.display_name).toBe("Ziggy");
		const derived = sessionReducer(
			renamed,
			eventsReceived([
				event("agent.profile_updated", { agent_id: "agt_anna", display_name: "Chris' agent" }),
			]),
		);
		expect(me(derived)?.agent.custom_name).toBeUndefined();
	});

	it("follows your own role: another admin made you a member, and the Hub settings follow", () => {
		const demoted = sessionReducer(
			signedIn,
			eventsReceived([event("user.role_changed", { user_id: "usr_anna", role: "member" })]),
		);
		expect(me(demoted)?.user.role).toBe("member");
		const promoted = sessionReducer(
			demoted,
			eventsReceived([event("user.role_changed", { user_id: "usr_anna", role: "admin" })]),
		);
		expect(me(promoted)?.user.role).toBe("admin");
	});

	it("keeps your role when someone else's changes", () => {
		const next = sessionReducer(
			signedIn,
			eventsReceived([event("user.role_changed", { user_id: "usr_bob", role: "member" })]),
		);
		expect(me(next)?.user.role).toBe("admin");
	});

	it("takes you as the hub says after a read again", () => {
		const fresh = { ...bootstrapExample.me, user: { ...bootstrapExample.me.user, version: 7 } };
		expect(me(sessionReducer(signedIn, meRefreshed(fresh)))?.user.version).toBe(7);
	});
});
