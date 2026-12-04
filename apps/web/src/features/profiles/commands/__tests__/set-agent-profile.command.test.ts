import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { ProfileChange } from "../../types/profiles.types";
import { createSetAgentProfileHandler, SetAgentProfileCommand } from "../set-agent-profile.command";

describe("SetAgentProfileCommand handler", () => {
	it("is the remote set_agent_profile command", () => {
		expect(withIdempotencyKey(SetAgentProfileCommand({ change: {} }), "k")).toMatchObject({
			type: "set_agent_profile",
			kind: "remote",
		});
	});

	it("saves the change and dispatches nothing: the event stream changes the profile", async () => {
		const dispatched: UnknownAction[] = [];
		const saved: { change: ProfileChange; key: string }[] = [];
		const handler = createSetAgentProfileHandler({
			listAgents: async () => [],
			getAgentProfile: () => Promise.reject(new Error("unused")),
			setAgentProfile: async (change, key) => {
				saved.push({ change, key });
			},
		});
		await handler(withIdempotencyKey(SetAgentProfileCommand({ change: { tags: ["api"] } }), "k1"), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(saved).toEqual([{ change: { tags: ["api"] }, key: "k1" }]);
		expect(dispatched).toEqual([]);
	});
});
