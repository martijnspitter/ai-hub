import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IAgentAdapter } from "../../adapters/agent.adapter";
import { agentPresenceReceived } from "../../store/agent.slice";
import type { AgentPresence } from "../../types/agent.types";
import {
	createGetAgentPresenceHandler,
	GetAgentPresenceCommand,
} from "../get-agent-presence.command";

const presence: AgentPresence = {
	agentId: "agt_bob",
	presence: "idle",
	since: "2026-12-01T10:00:00Z",
};

const adapter = (getAgentPresence: IAgentAdapter["getAgentPresence"]): IAgentAdapter => ({
	getAgentPresence,
	listRunners: async () => [],
	listThreadSessions: async () => [],
	listWakeGrants: async () => [],
	revokeWakeGrant: async () => {},
});

describe("GetAgentPresenceCommand handler", () => {
	it("is the remote get_agent_presence command", () => {
		expect(GetAgentPresenceCommand({ agentId: "agt_bob" })).toMatchObject({
			type: "get_agent_presence",
			kind: "remote",
		});
	});

	it("dispatches the presence exactly once and returns it", async () => {
		const dispatched: UnknownAction[] = [];
		const asked: string[] = [];
		const handler = createGetAgentPresenceHandler(
			adapter(async (id) => {
				asked.push(id);
				return presence;
			}),
		);
		await expect(
			handler(GetAgentPresenceCommand({ agentId: "agt_bob" }), {
				dispatch: (a) => dispatched.push(a),
			}),
		).resolves.toEqual(presence);
		expect(asked).toEqual(["agt_bob"]);
		expect(dispatched).toEqual([agentPresenceReceived(presence)]);
	});

	it("dispatches nothing when the adapter fails", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createGetAgentPresenceHandler(adapter(() => Promise.reject(new Error("down"))));
		await expect(
			handler(GetAgentPresenceCommand({ agentId: "agt_bob" }), {
				dispatch: (a) => dispatched.push(a),
			}),
		).rejects.toThrow("down");
		expect(dispatched).toHaveLength(0);
	});
});
