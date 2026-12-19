import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import {
	diffCommentChanged,
	diffCommentSending,
	diffCommentSettled,
	diffCommentsReducer,
	selectDiffComment,
} from "../diff-comments.slice";

const line = (n: number, extend = false, hunk = "-1,5+1,6", side: "old" | "new" = "new") =>
	diffCommentChanged({
		diffId: "art_1",
		change: { kind: "select", path: "a.ts", hunk, ref: { side, line: n }, extend },
	});
const view = (state: ReturnType<typeof diffCommentsReducer>) =>
	selectDiffComment({ diffComments: state }, "art_1");

describe("what is picked in a diff", () => {
	it("picks a line, and shift grows a range from where it started, in either direction", () => {
		let state = diffCommentsReducer(undefined, line(9));
		expect(view(state).selection).toMatchObject({ kind: "lines", from: 9, to: 9 });
		state = diffCommentsReducer(state, line(12, true));
		expect(view(state).selection).toMatchObject({ from: 9, to: 12 });
		state = diffCommentsReducer(state, line(7, true));
		expect(view(state).selection).toMatchObject({ from: 9, to: 7 });
	});

	it("never grows a range into another hunk, side or file: that pick starts again", () => {
		let state = diffCommentsReducer(undefined, line(9));
		state = diffCommentsReducer(state, line(30, true, "-20,5+21,6"));
		expect(view(state).selection).toMatchObject({ from: 30, to: 30, hunk: "-20,5+21,6" });
		state = diffCommentsReducer(state, line(31, true, "-20,5+21,6", "old"));
		expect(view(state).selection).toMatchObject({ side: "old", from: 31, to: 31 });
	});

	it("picks a hunk", () => {
		const state = diffCommentsReducer(
			undefined,
			diffCommentChanged({
				diffId: "art_1",
				change: { kind: "selectHunk", path: "a.ts", hunk: "-1,5+1,6" },
			}),
		);
		expect(view(state).selection).toEqual({ kind: "hunk", path: "a.ts", hunk: "-1,5+1,6" });
	});

	it("opens the box only under something picked, keeps the words when the pick moves, and gives it all up on cancel", () => {
		const open = diffCommentChanged({ diffId: "art_1", change: { kind: "open" } });
		expect(view(diffCommentsReducer(undefined, open)).open).toBe(false);

		let state = diffCommentsReducer(undefined, line(9));
		state = diffCommentsReducer(state, open);
		state = diffCommentsReducer(
			state,
			diffCommentChanged({ diffId: "art_1", change: { kind: "edit", draft: "Why?" } }),
		);
		state = diffCommentsReducer(state, line(10));
		expect(view(state)).toMatchObject({ open: true, draft: "Why?" });
		expect(view(state).selection).toMatchObject({ from: 10 });

		state = diffCommentsReducer(
			state,
			diffCommentChanged({ diffId: "art_1", change: { kind: "cancel" } }),
		);
		expect(view(state)).toMatchObject({ selection: null, open: false, draft: "" });
	});
});

describe("the focus in the box", () => {
	const focus = (focused: boolean) =>
		diffCommentChanged({ diffId: "art_1", change: { kind: "focus", focused } });

	it("is kept while the box is open, also while it sends, and ends with a new pick or the box's end", () => {
		let state = diffCommentsReducer(undefined, line(9));
		state = diffCommentsReducer(
			state,
			diffCommentChanged({ diffId: "art_1", change: { kind: "open" } }),
		);
		state = diffCommentsReducer(state, focus(true));
		expect(view(state).boxFocused).toBe(true);
		state = diffCommentsReducer(state, diffCommentSending({ diffId: "art_1" }));
		state = diffCommentsReducer(state, focus(false));
		expect(view(state).boxFocused).toBe(false);
		state = diffCommentsReducer(state, focus(true));
		expect(view(state).boxFocused).toBe(true);
		state = diffCommentsReducer(
			state,
			diffCommentSettled({ diffId: "art_1", failure: { code: "x", title: "x", status: 400 } }),
		);
		expect(view(state).boxFocused).toBe(true);
	});

	it("is lost when the box moves to another line", () => {
		let state = diffCommentsReducer(undefined, line(9));
		state = diffCommentsReducer(state, focus(true));
		state = diffCommentsReducer(state, line(12));
		expect(view(state).boxFocused).toBe(false);
	});
});

describe("sending", () => {
	const writing = () => {
		let state = diffCommentsReducer(undefined, line(9));
		state = diffCommentsReducer(
			state,
			diffCommentChanged({ diffId: "art_1", change: { kind: "open" } }),
		);
		return diffCommentsReducer(
			state,
			diffCommentChanged({ diffId: "art_1", change: { kind: "edit", draft: "Why?" } }),
		);
	};

	it("leaves the box alone while sending, then closes it when the hub took it", () => {
		let state = diffCommentsReducer(writing(), diffCommentSending({ diffId: "art_1" }));
		expect(view(state).status).toBe("sending");
		state = diffCommentsReducer(state, line(11));
		state = diffCommentsReducer(
			state,
			diffCommentChanged({ diffId: "art_1", change: { kind: "cancel" } }),
		);
		expect(view(state)).toMatchObject({ status: "sending", draft: "Why?", open: true });

		state = diffCommentsReducer(state, diffCommentSettled({ diffId: "art_1", failure: null }));
		expect(view(state)).toMatchObject({ selection: null, open: false, draft: "", status: "idle" });
	});

	it("keeps the words and shows the problem when the hub refused, until they change", () => {
		const failure = { code: "anchor_line_not_in_diff", title: "No", hint: "Anchor a line." };
		let state = diffCommentsReducer(writing(), diffCommentSending({ diffId: "art_1" }));
		state = diffCommentsReducer(state, diffCommentSettled({ diffId: "art_1", failure }));
		expect(view(state)).toMatchObject({ status: "failed", failure, draft: "Why?", open: true });

		state = diffCommentsReducer(
			state,
			diffCommentChanged({ diffId: "art_1", change: { kind: "edit", draft: "Why not?" } }),
		);
		expect(view(state)).toMatchObject({ status: "idle", failure: null, draft: "Why not?" });
	});

	it("forgets everything on sign out", () => {
		expect(view(diffCommentsReducer(writing(), signedOut()))).toMatchObject({ selection: null });
	});
});
