import { describe, expect, it } from "vitest";
import { emptyActionContext } from "@/core/actions/action";
import { ToggleOverviewSectionsCommand } from "../../commands/toggle-overview-sections.command";
import { overviewActions } from "../overview.action";

describe("overview.toggleSections (#549)", () => {
	const action = overviewActions[0];

	it("folds the details panel's sections", () => {
		expect(action?.command(emptyActionContext)).toEqual(ToggleOverviewSectionsCommand());
	});

	it("applies while a thread is open, on a key", () => {
		expect(action).toMatchObject({ where: "thread", keybinding: "shift+o" });
	});
});
