import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { handoffAgentsLoaded } from "../../store/handoffs.slice";
import type { HandoffAgent } from "../../types/handoffs.types";
import { createListAgentsHandler, ListAgentsCommand } from "../list-agents.command";

const agents: HandoffAgent[] = [
	{
		agentId: "agt_bob",
		name: "Bob's agent",
		handle: "bob/agent",
		owner: { id: "usr_bob", name: "Bob" },
		description: "Backend",
		expertise: "",
		tags: ["api"],
		repos: [],
	},
];

describe("ListAgentsCommand handler", () => {
	it("is the remote list_agents command", () => {
		expect(ListAgentsCommand()).toMatchObject({ type: "list_agents", kind: "remote" });
	});

	it("reads the agents and dispatches them once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createListAgentsHandler({
			listAgents: async () => agents,
			createHandoff: () => Promise.reject(new Error("unused")),
		});
		const result = await handler(ListAgentsCommand(), { dispatch: (a) => dispatched.push(a) });
		expect(result).toEqual(agents);
		expect(dispatched).toEqual([handoffAgentsLoaded(agents)]);
	});
});
