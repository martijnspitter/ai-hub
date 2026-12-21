import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { diffCommentChanged } from "../../store/diff-comments.slice";
import { ChangeDiffCommentCommand, changeDiffCommentHandler } from "../change-diff-comment.command";

describe("ChangeDiffCommentCommand handler", () => {
	it("dispatches diffCommentChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const payload = { diffId: "art_1", change: { kind: "edit", draft: "Why?" } } as const;

		await changeDiffCommentHandler(ChangeDiffCommentCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([diffCommentChanged(payload)]);
	});
});
