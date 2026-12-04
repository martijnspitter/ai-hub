import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { CycleThemeCommand } from "../../commands/cycle-theme.command";
import { SetThemeCommand } from "../../commands/set-theme.command";
import { themeActions } from "../theme.action";

const byId = (id: string) => themeActions.find((action) => action.id === id);

describe("theme actions", () => {
	it("theme.set creates the set command for the preference in the context", () => {
		expect(byId("theme.set")?.command(contextOf({ preference: "high-contrast" }))).toEqual(
			SetThemeCommand({ preference: "high-contrast" }),
		);
	});

	it("theme.set creates nothing without a preference (so the command centre doesn't list it)", () => {
		expect(byId("theme.set")?.command(emptyActionContext)).toBeNull();
	});

	it("theme.cycle creates the cycle command and has a key", () => {
		expect(byId("theme.cycle")?.command(emptyActionContext)).toEqual(CycleThemeCommand());
		expect(byId("theme.cycle")?.keybinding).toBe("g t");
	});
});
