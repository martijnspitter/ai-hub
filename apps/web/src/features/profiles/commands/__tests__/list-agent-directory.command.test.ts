import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IProfilesAdapter } from "../../adapters/profiles.adapter";
import { agentDirectoryLoaded } from "../../store/profiles.slice";
import type { AgentProfile } from "../../types/profiles.types";
import {
	createListAgentDirectoryHandler,
	ListAgentDirectoryCommand,
} from "../list-agent-directory.command";

const bob: AgentProfile = {
	agentId: "agt_1",
	name: "Bob's agent",
	customName: "",
	handle: "bob/agent",
	onBehalfOf: null,
	description: "",
	expertise: "payments",
	tags: [],
	repos: [],
	preferredRepo: "",
};

describe("ListAgentDirectoryCommand handler", () => {
	it("reads the directory with the filter and dispatches exactly once", async () => {
		const filter = { expertise: "payments", repo: "" };
		let asked: unknown;
		const adapter = {
			listAgents: async (f: unknown) => {
				asked = f;
				return [bob];
			},
		} as unknown as IProfilesAdapter;
		const dispatched: UnknownAction[] = [];

		await createListAgentDirectoryHandler(adapter)(ListAgentDirectoryCommand(filter), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(asked).toEqual(filter);
		expect(dispatched).toEqual([agentDirectoryLoaded({ filter, agents: [bob] })]);
	});
});
