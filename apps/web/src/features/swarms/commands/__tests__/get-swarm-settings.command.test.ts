import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { swarmSettingsLoaded } from "../../store/swarms.slice";
import type { SwarmSettings } from "../../types/swarms.types";
import {
	createGetSwarmSettingsHandler,
	GetSwarmSettingsCommand,
} from "../get-swarm-settings.command";

const settings: SwarmSettings = {
	model: "opus",
	subAgentModel: "",
	maxSubAgents: 2,
	hubMaxSubAgents: 4,
};

describe("GetSwarmSettingsCommand handler", () => {
	it("is the remote get_swarm_settings command", () => {
		expect(GetSwarmSettingsCommand()).toMatchObject({ type: "get_swarm_settings", kind: "remote" });
	});

	it("reads the settings and dispatches them once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createGetSwarmSettingsHandler({
			listSwarms: async () => ({ live: [], archived: [] }),
			getSwarmChannel: () => Promise.reject(new Error("unused")),
			getSettings: async () => settings,
			setSettings: () => Promise.reject(new Error("unused")),
		});
		await handler(GetSwarmSettingsCommand(), { dispatch: (a) => dispatched.push(a) });
		expect(dispatched).toEqual([swarmSettingsLoaded(settings)]);
	});
});
