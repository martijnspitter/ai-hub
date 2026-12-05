import { describe, expect, it } from "vitest";
import { emptyActionContext } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { swarmTabActions } from "../swarm-tabs.action";

describe("the swarms list's tabs", () => {
	it("are places: each is a navigation, from `1` and `2` or the command centre", () => {
		const [live, archived] = swarmTabActions;
		expect(live?.command(emptyActionContext)).toEqual(NavigateCommand({ path: "/swarms" }));
		expect(archived?.command(emptyActionContext)).toEqual(
			NavigateCommand({ path: "/swarms?tab=archived" }),
		);
		expect(swarmTabActions.map((action) => [action.where, action.keybinding])).toEqual([
			["swarms", "1"],
			["swarms", "2"],
		]);
	});
});
