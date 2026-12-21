import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { withThenOpen } from "@/core/commands/then-open";
import { OpenSettingsCommand } from "../../commands/open-settings.command";
import { settingsActions } from "../settings.action";

const byId = (id: string) => settingsActions.find((action) => action.id === id);

describe("settings actions", () => {
	it("opens Settings with ⌘, and g s", () => {
		expect(byId("settings.open")?.keybinding).toBe("mod+,");
		expect(byId("settings.open")?.command(emptyActionContext)).toEqual(
			withThenOpen(OpenSettingsCommand({ section: "profile" })),
		);
		expect(byId("settings.profile")?.keybinding).toBe("g s");
	});
	it("gives every section a chord", () => {
		for (const [id, section] of [
			["settings.appearance", "appearance"],
			["settings.notifications", "notifications"],
			["settings.agent", "agent"],
			["settings.repos", "repos"],
			["settings.commands", "commands"],
			["settings.org", "org"],
			["settings.members", "members"],
			["settings.connections", "connections"],
			["settings.about", "about"],
			["settings.audit", "audit"],
		] as const) {
			expect(byId(id)?.command(emptyActionContext)).toEqual(
				withThenOpen(OpenSettingsCommand({ section })),
			);
			expect(byId(id)?.keybinding).toMatch(/^g [a-z]$/);
		}
	});
	it("goes back to where settings was opened from, on Esc, only in settings", () => {
		expect(byId("settings.back")?.where).toBe("settings");
		expect(byId("settings.back")?.keybinding).toBe("escape");
		expect(byId("settings.back")?.command(contextOf({ returnTo: "/inbox" }))).toEqual(
			NavigateCommand({ path: "/inbox" }),
		);
		expect(byId("settings.back")?.command(emptyActionContext)).toEqual(
			NavigateCommand({ path: "/" }),
		);
	});
});
