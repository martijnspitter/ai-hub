import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import { composerMeReducer, selectComposerMe } from "../composer-me.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const agent = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna's agent",
} as const;

const bootstrap: HubBootstrap = {
	me: {
		user: { ...anna, email: "anna@acme.test", role: "admin", created_at: "2026-12-01T10:00:00Z" },
		agent: { ...agent, kind: "personal", created_at: "2026-12-01T10:00:00Z" },
		acting_as: anna,
	},
	channels: [],
	seq: 0,
	inbox_pending: 0,
	connected_services: [],
};

const renamed: HubEvent = {
	seq: 1,
	id: "evt_1",
	type: "user.profile_updated",
	occurred_at: "2026-12-01T10:10:00Z",
	actor: anna,
	subject: "space:x",
	payload: { user_id: "usr_anna", display_name: "Chris" },
};

const select = (state: ReturnType<typeof composerMeReducer>) =>
	selectComposerMe({ composerMe: state });

describe("composer me slice", () => {
	it("is empty before the bootstrap and again after signing out", () => {
		const signedIn = composerMeReducer(undefined, bootstrapReceived(bootstrap));
		expect(select(composerMeReducer(undefined, { type: "init" }))).toBeNull();
		expect(select(composerMeReducer(signedIn, signedOut()))).toBeNull();
	});

	it("seeds from the bootstrap: who you act as and your agent's handle", () => {
		const state = composerMeReducer(undefined, bootstrapReceived(bootstrap));
		expect(select(state)).toEqual({ actor: anna, agentHandle: "anna/agent" });
	});

	it("follows your rename (#402)", () => {
		const signedIn = composerMeReducer(undefined, bootstrapReceived(bootstrap));
		const next = composerMeReducer(signedIn, eventsReceived([renamed]));
		expect(select(next)?.actor.display_name).toBe("Chris");
		expect(select(next)?.agentHandle).toBe("anna/agent");
	});
});
