import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { noticeDismissed } from "@/core/store/notices.slice";
import { DismissNoticeCommand, dismissNoticeHandler } from "../dismiss-notice.command";

describe("DismissNoticeCommand handler", () => {
	it("dispatches noticeDismissed exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await dismissNoticeHandler(DismissNoticeCommand({ noticeId: "n1" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([noticeDismissed("n1")]);
	});
});
