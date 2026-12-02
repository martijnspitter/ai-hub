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
});
