import { describe, expect, it } from "vitest";
import { maxMessageLength, messageExcess } from "../message-length";

describe("messageExcess", () => {
	it("is 0 up to the limit and counts what is past it", () => {
		expect(messageExcess("a".repeat(maxMessageLength))).toBe(0);
		expect(messageExcess("a".repeat(maxMessageLength + 3))).toBe(3);
		expect(messageExcess("abcdef", 4)).toBe(2);
	});

	it("counts as the hub does: characters, not UTF-16 units, without the blank ends", () => {
		expect(messageExcess("👍👍👍", 3)).toBe(0);
		expect(messageExcess("👍👍👍👍", 3)).toBe(1);
		expect(messageExcess("  abc \n", 3)).toBe(0);
	});
});
