import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { AgentProfile } from "../../types/profiles.types";
import {
	agentProfileLoaded,
	profileDraftChanged,
	profilesReducer,
	selectAgentProfile,
	selectProfileDraft,
} from "../profiles.slice";

const bob = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" } as const;
const profile: AgentProfile = {
	agentId: "agt_bob",
	name: "Bob's agent",
	customName: "",
	mentionName: "",
	handle: "bob/agent",
	onBehalfOf: { id: "usr_bob", name: "Bob", handle: "bob" },
	description: "",
	expertise: "",
	tags: [],
	repos: ["github.com/acme/api"],
	preferredRepo: "",
};

function updated(agentId: string, description: string, preferredRepo?: string): HubEvent {
	return {
		seq: 1,
		id: "evt_1",
		type: "agent.profile_updated",
		occurred_at: "2026-12-01T10:05:00Z",
		actor: bob,
		subject: `agent:${agentId}`,
		payload: {
			agent_id: agentId,
			description,
			expertise: "Billing",
			tags: ["api"],
			...(preferredRepo ? { preferred_repo: preferredRepo } : {}),
		},
	};
}

const state = (...actions: Parameters<typeof profilesReducer>[1][]) =>
	actions.reduce(profilesReducer, profilesReducer(undefined, { type: "@@init" }));
const root = (profiles: ReturnType<typeof state>) => ({ profiles });

describe("profiles slice", () => {
	it("keeps the profiles it read", () => {
		expect(selectAgentProfile(root(state(agentProfileLoaded(profile))), "agt_bob")).toEqual(
			profile,
		);
		expect(selectAgentProfile(root(state()), "agt_bob")).toBeNull();
	});

	it("changes the written part of a profile it holds on agent.profile_updated, keeping the repos", () => {
		const s = state(agentProfileLoaded(profile), eventsReceived([updated("agt_bob", "Backend")]));
		expect(selectAgentProfile(root(s), "agt_bob")).toEqual({
			...profile,
			description: "Backend",
			expertise: "Billing",
			tags: ["api"],
		});
	});

	it("follows the preferred repo, and clears it when the event has none", () => {
		const s = state(
			agentProfileLoaded(profile),
			eventsReceived([updated("agt_bob", "", "github.com/acme/api")]),
		);
		expect(selectAgentProfile(root(s), "agt_bob")?.preferredRepo).toBe("github.com/acme/api");
		const cleared = profilesReducer(s, eventsReceived([updated("agt_bob", "")]));
		expect(selectAgentProfile(root(cleared), "agt_bob")?.preferredRepo).toBe("");
	});

	it("ignores the profile of an agent it never read", () => {
		const s = state(eventsReceived([updated("agt_other", "Backend")]));
		expect(selectAgentProfile(root(s), "agt_other")).toBeNull();
	});

	it("keeps drafts by view scope until the view ends", () => {
		const typed = state(
			profileDraftChanged({ scope: "s1", change: { description: "Back" } }),
			profileDraftChanged({ scope: "s1", change: { tags: "api" } }),
		);
		expect(selectProfileDraft(root(typed), "s1")).toEqual({ description: "Back", tags: "api" });
		expect(selectProfileDraft(root(profilesReducer(typed, viewScopeEnded("s1"))), "s1")).toBeNull();
	});

	it("forgets everything when signed out", () => {
		const s = profilesReducer(state(agentProfileLoaded(profile)), signedOut());
		expect(selectAgentProfile(root(s), "agt_bob")).toBeNull();
	});
});

describe("names (#402)", () => {
	const event = (type: string, payload: Record<string, unknown>): HubEvent => ({
		seq: 2,
		id: "evt_2",
		type,
		occurred_at: "2026-12-01T10:06:00Z",
		actor: bob,
		subject: "x",
		payload,
	});

	it("names the agent from agent.profile_updated, and returns to the derived name", () => {
		const named = state(
			agentProfileLoaded(profile),
			eventsReceived([
				event("agent.profile_updated", {
					agent_id: "agt_bob",
					description: "",
					expertise: "",
					tags: [],
					display_name: "Ziggy",
					name: "Ziggy",
					mention_name: "ziggy",
				}),
			]),
		);
		expect(selectAgentProfile(root(named), "agt_bob")).toMatchObject({
			name: "Ziggy",
			customName: "Ziggy",
			mentionName: "ziggy",
		});
		const derived = state(
			agentProfileLoaded({
				...profile,
				name: "Ziggy",
				customName: "Ziggy",
				mentionName: "ziggy",
			}),
			eventsReceived([
				event("agent.profile_updated", {
					agent_id: "agt_bob",
					description: "",
					expertise: "",
					tags: [],
					display_name: "Bob's agent",
				}),
			]),
		);
		expect(selectAgentProfile(root(derived), "agt_bob")).toMatchObject({
			name: "Bob's agent",
			customName: "",
			mentionName: "",
		});
	});

	it("leaves the name alone when the event carries none (older events, other changes)", () => {
		const s = state(
			agentProfileLoaded({ ...profile, name: "Ziggy", customName: "Ziggy" }),
			eventsReceived([updated("agt_bob", "Backend")]),
		);
		expect(selectAgentProfile(root(s), "agt_bob")).toMatchObject({
			name: "Ziggy",
			customName: "Ziggy",
		});
	});

	it("follows the owner's rename: their name, and a derived agent name, but not a custom one", () => {
		const renamed = eventsReceived([
			event("user.profile_updated", { user_id: "usr_bob", display_name: "Robert" }),
		]);
		expect(
			selectAgentProfile(root(state(agentProfileLoaded(profile), renamed)), "agt_bob"),
		).toMatchObject({
			name: "Robert's agent",
			onBehalfOf: { id: "usr_bob", name: "Robert", handle: "bob" },
		});
		const custom = { ...profile, name: "Ziggy", customName: "Ziggy" };
		expect(
			selectAgentProfile(root(state(agentProfileLoaded(custom), renamed)), "agt_bob"),
		).toMatchObject({
			name: "Ziggy",
			onBehalfOf: { name: "Robert" },
		});
	});
});
