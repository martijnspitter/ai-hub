import { describe, expect, it } from "vitest";
import { fuzzyScore } from "../fuzzy";

describe("fuzzyScore", () => {
	it("matches an empty query with everything", () => {
		expect(fuzzyScore("", "Go to inbox")).toBe(0);
	});

	it("matches letters in order, ignoring case, and nothing else", () => {
		expect(fuzzyScore("gti", "Go to inbox")).not.toBeNull();
		expect(fuzzyScore("ibx", "Go to Inbox")).not.toBeNull();
		expect(fuzzyScore("xob", "Go to inbox")).toBeNull();
		expect(fuzzyScore("zz", "Go to inbox")).toBeNull();
	});

	it("ranks a prefix above a word start above a scattered match", () => {
		const prefix = fuzzyScore("inb", "Inbox") ?? Number.NEGATIVE_INFINITY;
		const wordStart = fuzzyScore("inb", "Go to inbox") ?? Number.NEGATIVE_INFINITY;
		const scattered = fuzzyScore("inb", "pixel and bar") ?? Number.NEGATIVE_INFINITY;
		expect(prefix).toBeGreaterThan(wordStart);
		expect(wordStart).toBeGreaterThan(scattered);
	});

	it("prefers the shorter text when the match is equal", () => {
		expect(fuzzyScore("dev", "dev")).toBeGreaterThan(fuzzyScore("dev", "dev-tools") ?? 0);
	});
});
