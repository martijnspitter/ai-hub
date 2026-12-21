import { describe, expect, it } from "vitest";
import { toApiSubject } from "../anchored-comments.adapter";

describe("toApiSubject", () => {
	it("names a message by its id", () => {
		expect(toApiSubject({ kind: "message", messageId: "msg_1" })).toEqual({
			kind: "message",
			message_id: "msg_1",
		});
	});

	it("spells a range of lines and a hunk the way the API does, leaving out what is not there", () => {
		expect(
			toApiSubject({
				kind: "diff",
				diffId: "art_1",
				path: "a.ts",
				side: "old",
				line: 9,
				endLine: 12,
			}),
		).toEqual({ kind: "diff", diff_id: "art_1", path: "a.ts", side: "old", line: 9, end_line: 12 });
		expect(
			toApiSubject({ kind: "diff", diffId: "art_1", path: "a.ts", hunk: "-14,9+14,17" }),
		).toEqual({
			kind: "diff",
			diff_id: "art_1",
			path: "a.ts",
			hunk: "-14,9+14,17",
		});
	});
});
