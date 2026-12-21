import { describe, expect, it } from "vitest";
import { comparisonHref } from "../diff-comparison-href.mapper";

const where = {
	threadId: "msg_1",
	threadPath: "/channels/dev/threads/msg_1",
	surface: "panel",
	mode: undefined,
} as const;

describe("comparisonHref (#849)", () => {
	it("opens beside the thread when the version was in the panel", () => {
		expect(comparisonHref(where, "art_cmp")).toBe(
			"/channels/dev/threads/msg_1?panel=diff%3Aart_cmp",
		);
	});

	it("opens on the page when the version was on it, and where the thread's path is not known", () => {
		expect(comparisonHref({ ...where, surface: "page" }, "art_cmp")).toBe(
			"/threads/msg_1/diff/art_cmp",
		);
		expect(comparisonHref({ ...where, threadPath: "" }, "art_cmp")).toBe(
			"/threads/msg_1/diff/art_cmp",
		);
	});

	it("keeps an explicit mode", () => {
		expect(comparisonHref({ ...where, surface: "page", mode: "split" }, "art_cmp")).toBe(
			"/threads/msg_1/diff/art_cmp?mode=split",
		);
	});
});
