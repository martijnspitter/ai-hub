import { describe, expect, it } from "vitest";
import { draftKeyOf } from "../draft-key.mapper";

describe("draftKeyOf", () => {
	it("names the space and the thread, so each composer keeps its own text", () => {
		expect(draftKeyOf({ kind: "channel", channelId: "spc_1" }, "thr_1")).toBe(
			"composer:channel:spc_1:thr_1",
		);
		expect(draftKeyOf({ kind: "channel", channelId: "spc_1" }, null)).toBe(
			"composer:channel:spc_1:new",
		);
		expect(draftKeyOf({ kind: "direct", conversationId: "spc_2" }, null)).toBe(
			"composer:direct:spc_2:new",
		);
		expect(draftKeyOf({ kind: "self", conversationId: null, partnerHandle: "anna" }, null)).toBe(
			"composer:self:anna:new",
		);
	});

	it("has no key without a place to write", () => {
		expect(draftKeyOf(null, null)).toBeNull();
	});
});
