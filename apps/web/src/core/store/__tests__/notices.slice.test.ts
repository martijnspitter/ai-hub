import { describe, expect, it } from "vitest";
import { noticeDismissed, noticeRaised, noticesReducer } from "../notices.slice";

describe("notices slice", () => {
	it("adds raised notices and removes dismissed ones", () => {
		const raised = noticeRaised({ code: "not_found", title: "Not Found" });
		let state = noticesReducer(undefined, raised);
		expect(state.items).toEqual([raised.payload]);

		state = noticesReducer(state, noticeDismissed(raised.payload.id));
		expect(state.items).toEqual([]);
	});

	it("keeps at most three notices, the newest", () => {
		let state = noticesReducer(undefined, { type: "init" });
		const raised = ["a", "b", "c", "d", "e"].map((code) => noticeRaised({ code, title: code }));
		for (const action of raised) state = noticesReducer(state, action);
		expect(state.items.map((notice) => notice.failure.code)).toEqual(["c", "d", "e"]);
	});
});
