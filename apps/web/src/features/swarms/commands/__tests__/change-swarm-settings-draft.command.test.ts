import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { swarmSettingsDraftChanged } from "../../store/swarms.slice";
import {
	ChangeSwarmSettingsDraftCommand,
	changeSwarmSettingsDraftHandler,
} from "../change-swarm-settings-draft.command";

describe("ChangeSwarmSettingsDraftCommand handler", () => {
	it("dispatches swarmSettingsDraftChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { maxSubAgents: "3" } };
		await changeSwarmSettingsDraftHandler(ChangeSwarmSettingsDraftCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([swarmSettingsDraftChanged(change)]);
	});
});
