import { describe, expect, it } from "vitest";
import { mergeTranslations } from "@/core/i18n/translate";
import { translations } from "../src/app/i18n";

describe("translation bundle", () => {
	it("throws on a key two files define", () => {
		expect(() => mergeTranslations({ "a.b": "x" }, { "a.b": "y" })).toThrow("a.b");
	});

	it("has no empty texts", () => {
		expect(Object.entries(translations).filter(([, text]) => text.trim() === "")).toEqual([]);
	});
});
