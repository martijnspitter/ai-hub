import { describe, expect, it } from "vitest";
import { toPushTexts } from "../push-texts.mapper";

describe("toPushTexts", () => {
	it("has a translated text for every kind of inbox item and a fallback", () => {
		const texts = toPushTexts();

		expect(texts.title).toBe("AI Hub");
		expect(Object.keys(texts.kinds).sort()).toEqual([
			"ask",
			"confused",
			"dm",
			"follow",
			"mention",
			"reply",
			"scheduled_message_failed",
		]);
		expect(texts.kinds.ask).toBe("Someone asks you something");
		expect(texts.kinds.reply).toBe("Someone replied in your thread");
		expect(texts.fallback).toBe("You have something new in your inbox");
	});

	it("names nobody and quotes nothing: a push has no message content", () => {
		for (const text of Object.values(toPushTexts().kinds)) {
			expect(text).not.toMatch(/[{}]/);
		}
	});
});
