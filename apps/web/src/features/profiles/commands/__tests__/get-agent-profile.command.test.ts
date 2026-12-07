import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { agentProfileLoaded } from "../../store/profiles.slice";
import type { AgentProfile } from "../../types/profiles.types";
import { createGetAgentProfileHandler, GetAgentProfileCommand } from "../get-agent-profile.command";

const profile: AgentProfile = {
	agentId: "agt_bob",
	name: "Bob's agent",
	customName: "",
	handle: "bob/agent",
	onBehalfOf: { id: "usr_bob", name: "Bob", handle: "bob" },
	description: "Backend",
	expertise: "",
	tags: ["api"],
	repos: [],
	preferredRepo: "",
};

describe("GetAgentProfileCommand handler", () => {
	it("is the remote get_agent_profile command", () => {
		expect(GetAgentProfileCommand({ agentId: "agt_bob" })).toMatchObject({
			type: "get_agent_profile",
			kind: "remote",
		});
	});

	it("reads the profile and dispatches it once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createGetAgentProfileHandler({
			listAgents: async () => [],
			getAgentProfile: async () => profile,
			setAgentProfile: () => Promise.reject(new Error("unused")),
		});
		const result = await handler(GetAgentProfileCommand({ agentId: "agt_bob" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(result).toEqual(profile);
		expect(dispatched).toEqual([agentProfileLoaded(profile)]);
	});
});
