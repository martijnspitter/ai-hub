import { describe, expect, it } from "vitest";
import { isSettingsSection, sectionAllowed, toSettingsNav } from "../settings.mapper";

describe("settings mapper", () => {
	it("shows the Hub group's Org, Members, Connections, About and Audit log to admins only, Repos and Commands to everyone", () => {
		expect(toSettingsNav(true).map((group) => group.id)).toEqual(["account", "agent", "hub"]);
		expect(toSettingsNav(false).map((group) => group.id)).toEqual(["account", "agent", "hub"]);
		const hub = (isAdmin: boolean) =>
			toSettingsNav(isAdmin)
				.find((group) => group.id === "hub")
				?.items.map((item) => item.id);
		expect(hub(true)).toEqual([
			"repos",
			"commands",
			"org",
			"members",
			"connections",
			"about",
			"audit",
		]);
		expect(hub(false)).toEqual(["repos", "commands"]);
	});
	it("links every section to /settings/<id>", () => {
		const links = toSettingsNav(true).flatMap((group) => group.items.map((item) => item.to));
		expect(links).toEqual([
			"/settings/profile",
			"/settings/appearance",
			"/settings/notifications",
			"/settings/agent",
			"/settings/repos",
			"/settings/commands",
			"/settings/org",
			"/settings/members",
			"/settings/connections",
			"/settings/about",
			"/settings/audit",
		]);
	});
	it("keeps admin-only sections from members", () => {
		expect(sectionAllowed("org", false)).toBe(false);
		expect(sectionAllowed("org", true)).toBe(true);
		expect(sectionAllowed("members", false)).toBe(false);
		expect(sectionAllowed("members", true)).toBe(true);
		expect(sectionAllowed("connections", false)).toBe(false);
		expect(sectionAllowed("connections", true)).toBe(true);
		expect(sectionAllowed("about", false)).toBe(false);
		expect(sectionAllowed("about", true)).toBe(true);
		expect(sectionAllowed("audit", false)).toBe(false);
		expect(sectionAllowed("audit", true)).toBe(true);
		expect(sectionAllowed("profile", false)).toBe(true);
		expect(sectionAllowed("repos", false)).toBe(true);
		expect(sectionAllowed("commands", false)).toBe(true);
	});
	it("knows its sections", () => {
		expect(isSettingsSection("agent")).toBe(true);
		expect(isSettingsSection("nope")).toBe(false);
	});
});
