import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { selectThemePreference, themeChanged, themeReducer } from "../theme.slice";

describe("theme slice", () => {
	it("starts on system and holds the preference a command set", () => {
		const initial = themeReducer(undefined, { type: "init" });
		expect(selectThemePreference({ theme: initial })).toBe("system");
		const dark = themeReducer(initial, themeChanged("dark"));
		expect(selectThemePreference({ theme: dark })).toBe("dark");
	});

	it("survives signing out: it is the browser's, not the account's", () => {
		const dark = themeReducer(undefined, themeChanged("dark"));
		expect(selectThemePreference({ theme: themeReducer(dark, signedOut()) })).toBe("dark");
	});
});
