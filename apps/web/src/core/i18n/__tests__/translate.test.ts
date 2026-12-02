import { describe, expect, it } from "vitest";
import { en } from "../en";
import { isTranslationKey, translate } from "../translate";

describe("translate", () => {
	it("returns the English text for a key", () => {
		expect(translate("nav.channels")).toBe("Channels");
	});

	it("interpolates named placeholders and leaves unknown ones alone", () => {
		expect(translate("serverInfo.version", { version: "1.2.3" })).toBe("Hub 1.2.3");
		expect(translate("serverInfo.version", { other: "x" })).toBe("Hub {version}");
	});

	it("recognises runtime keys such as problem codes", () => {
		expect(isTranslationKey("problem.hub_unreachable")).toBe(true);
		expect(isTranslationKey("problem.something_new")).toBe(false);
		expect(isTranslationKey("toString")).toBe(false);
	});

	it("has no empty texts", () => {
		expect(Object.entries(en).filter(([, text]) => text.trim() === "")).toEqual([]);
	});
});
