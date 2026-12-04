import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { SwarmSettingsChange } from "../../types/swarms.types";
import {
	createSetSwarmSettingsHandler,
	SetSwarmSettingsCommand,
} from "../set-swarm-settings.command";

describe("SetSwarmSettingsCommand handler", () => {
	it("is the remote set_swarm_settings command", () => {
		expect(SetSwarmSettingsCommand({ change: {}, key: "k" })).toMatchObject({
			type: "set_swarm_settings",
			kind: "remote",
		});
	});

	it("saves the change and dispatches nothing: the event stream changes the settings", async () => {
		const dispatched: UnknownAction[] = [];
		const saved: { change: SwarmSettingsChange; key: string }[] = [];
		const handler = createSetSwarmSettingsHandler({
			getSwarmChannel: () => Promise.reject(new Error("unused")),
			getSettings: () => Promise.reject(new Error("unused")),
			setSettings: async (change, key) => {
				saved.push({ change, key });
			},
		});
		await handler(SetSwarmSettingsCommand({ change: { model: "opus" }, key: "k1" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(saved).toEqual([{ change: { model: "opus" }, key: "k1" }]);
		expect(dispatched).toEqual([]);
	});
});
