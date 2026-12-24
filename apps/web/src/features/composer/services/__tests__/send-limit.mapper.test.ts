import { describe, expect, it } from "vitest";
import { toTooLong } from "../send-limit.mapper";

describe("toTooLong", () => {
	it("says nothing about a text that can be sent", () => {
		expect(toTooLong("", false)).toBeNull();
		expect(toTooLong("a".repeat(40_000), false)).toBeNull();
		expect(toTooLong("a".repeat(4_000), true)).toBeNull();
	});

	it("says the limit, what to do and how far over it is", () => {
		expect(toTooLong("a".repeat(41_204), false)).toEqual({
			line: "Too long to send: a message holds up to 40,000 characters. Shorten it, or send it in parts.",
			over: "1,204 over",
		});
	});

	it("holds a reply that answers an ask to an answer's limit", () => {
		expect(toTooLong("a".repeat(4_001), true)).toEqual({
			line: "Too long for an answer, which holds up to 4,000 characters. Shorten it, or reply without answering.",
			over: "1 over",
		});
	});
});
