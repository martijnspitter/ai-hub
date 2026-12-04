import { describe, expect, it } from "vitest";
import { isThemePreference, nextThemePreference, toThemePreference } from "../theme-preference";

describe("theme preference", () => {
	it("cycles system, light, dark, high contrast and around", () => {
		expect(nextThemePreference("system")).toBe("light");
		expect(nextThemePreference("light")).toBe("dark");
		expect(nextThemePreference("dark")).toBe("high-contrast");
		expect(nextThemePreference("high-contrast")).toBe("system");
	});

	it("treats anything unknown as system", () => {
		expect(toThemePreference("dark")).toBe("dark");
		expect(toThemePreference("solarized")).toBe("system");
		expect(toThemePreference(null)).toBe("system");
		expect(isThemePreference("light")).toBe(true);
		expect(isThemePreference("")).toBe(false);
	});
});
