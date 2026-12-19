import { describe, expect, it } from "vitest";
import { initialDiffComment } from "../../types/anchored-comments.types";
import { toCommentContext } from "../comment-context.mapper";

describe("toCommentContext", () => {
	it("is empty while nothing is picked", () => {
		expect(toCommentContext("art_1", "msg_root", initialDiffComment)).toEqual({});
	});

	it("says the range with its first line first, and whether the box is open and what is in it", () => {
		expect(
			toCommentContext("art_1", "msg_root", {
				...initialDiffComment,
				open: true,
				draft: "Why?",
				selection: { kind: "lines", path: "a.ts", hunk: "-1,5+1,6", side: "old", from: 12, to: 9 },
			}),
		).toEqual({
			diffId: "art_1",
			commentSelected: "true",
			commentOpen: "true",
			commentFocused: "false",
			commentSending: "false",
			commentBody: "Why?",
			commentThreadId: "msg_root",
			commentPath: "a.ts",
			commentSide: "old",
			commentLine: "9",
			commentEndLine: "12",
		});
	});

	it("says whether the focus is in the box", () => {
		expect(
			toCommentContext("art_1", "msg_root", {
				...initialDiffComment,
				open: true,
				boxFocused: true,
				selection: { kind: "hunk", path: "a.ts", hunk: "-14,9+14,17" },
			}),
		).toMatchObject({ commentFocused: "true" });
	});

	it("names a hunk by its numbers", () => {
		expect(
			toCommentContext("art_1", "msg_root", {
				...initialDiffComment,
				selection: { kind: "hunk", path: "a.ts", hunk: "-14,9+14,17" },
			}),
		).toMatchObject({ commentHunk: "-14,9+14,17", commentOpen: "false" });
	});
});
