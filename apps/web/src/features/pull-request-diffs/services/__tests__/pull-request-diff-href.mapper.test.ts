import { describe, expect, it } from "vitest";
import { pullRequestDiffHref } from "../pull-request-diff-href.mapper";

describe("pullRequestDiffHref (#445)", () => {
	const thread = { threadId: "msg_1", threadPath: "/channels/dev/threads/msg_1" };

	it("opens the panel beside the thread", () => {
		expect(pullRequestDiffHref({ ...thread, narrow: false }, "art_9")).toBe(
			"/channels/dev/threads/msg_1?panel=diff%3Aart_9",
		);
	});

	it("opens the page on a phone, and where the thread's path is not known", () => {
		expect(pullRequestDiffHref({ ...thread, narrow: true }, "art_9")).toBe(
			"/threads/msg_1/diff/art_9",
		);
		expect(pullRequestDiffHref({ threadId: "msg_1", threadPath: "", narrow: false }, "art_9")).toBe(
			"/threads/msg_1/diff/art_9",
		);
	});
});
