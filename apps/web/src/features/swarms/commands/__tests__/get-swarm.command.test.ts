import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { swarmChannelLoaded } from "../../store/swarms.slice";
import type { SwarmChannel } from "../../types/swarms.types";
import { createGetSwarmHandler, GetSwarmCommand } from "../get-swarm.command";

const channel: SwarmChannel = {
	swarm: { id: "swm_1", title: "Migrate tests", working: true, subAgents: [] },
	threads: {},
};

describe("GetSwarmCommand handler", () => {
	it("is the remote get_swarm command", () => {
		expect(GetSwarmCommand({ swarmId: "swm_1" })).toMatchObject({
			type: "get_swarm",
			kind: "remote",
		});
	});

	it("reads the channel and dispatches it once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createGetSwarmHandler({
			listSwarms: async () => ({ live: [], archived: [] }),
			getSwarmChannel: async () => channel,
			getSettings: () => Promise.reject(new Error("unused")),
			setSettings: () => Promise.reject(new Error("unused")),
		});
		const result = await handler(GetSwarmCommand({ swarmId: "swm_1" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(result).toEqual(channel);
		expect(dispatched).toEqual([swarmChannelLoaded(channel)]);
	});
});
