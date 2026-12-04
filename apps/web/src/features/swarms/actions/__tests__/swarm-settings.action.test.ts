import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { SetSwarmSettingsCommand } from "../../commands/set-swarm-settings.command";
import { toSwarmSettingsSaveContext } from "../../services/swarms.mapper";
import { swarmSettingsActions } from "../swarm-settings.action";

const [save] = swarmSettingsActions;

describe("swarmSettings.save", () => {
	it("saves the fields that changed, the limit as a number", () => {
		const change = { model: "opus", maxSubAgents: 3 };

		expect(save?.command(contextOf(toSwarmSettingsSaveContext(change)))).toEqual(
			SetSwarmSettingsCommand({ change }),
		);
	});

	it("creates nothing when nothing changed", () => {
		expect(save?.command(emptyActionContext)).toBeNull();
	});
});
