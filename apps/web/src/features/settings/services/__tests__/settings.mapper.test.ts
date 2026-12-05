import { describe, expect, it } from "vitest";
import { isSettingsSection, sectionAllowed, toSettingsNav } from "../settings.mapper";

describe("settings mapper", () => {
	it("shows the Hub group to admins only", () => {
		expect(toSettingsNav(true).map((group) => group.id)).toEqual(["account", "agent", "hub"]);
		expect(toSettingsNav(false).map((group) => group.id)).toEqual(["account", "agent"]);
	});
	it("links every section to /settings/<id>", () => {
		const links = toSettingsNav(true).flatMap((group) => group.items.map((item) => item.to));
		expect(links).toEqual([
			"/settings/profile",
			"/settings/appearance",
			"/settings/notifications",
			"/settings/agent",
			"/settings/about",
			"/settings/audit",
		]);
	});
	it("keeps admin-only sections from members", () => {
		expect(sectionAllowed("about", false)).toBe(false);
		expect(sectionAllowed("about", true)).toBe(true);
		expect(sectionAllowed("audit", false)).toBe(false);
		expect(sectionAllowed("audit", true)).toBe(true);
		expect(sectionAllowed("profile", false)).toBe(true);
	});
	it("knows its sections", () => {
		expect(isSettingsSection("agent")).toBe(true);
		expect(isSettingsSection("nope")).toBe(false);
	});
});
