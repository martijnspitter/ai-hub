import { describe, expect, it } from "vitest";
import { spacePath } from "../space-link.mapper";

describe("spacePath", () => {
	it("is the path of a space's chat without a thread", () => {
		expect(spacePath({ kind: "channel", channel: "dev" })).toBe("/channels/dev");
		expect(spacePath({ kind: "direct", conversationId: "spc_1" })).toBe("/direct/spc_1");
		expect(spacePath({ kind: "self" })).toBe("/me");
	});
});
