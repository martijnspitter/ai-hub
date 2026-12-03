import { describe, expect, it } from "vitest";
import { viewScopeEnded } from "@/core/store/view-scope";
import {
	hiddenThreadListsReducer,
	selectThreadListHidden,
	threadListToggled,
} from "../hidden-thread-lists.slice";

const root = (state: ReturnType<typeof hiddenThreadListsReducer>) => ({ hiddenThreadLists: state });

describe("hiddenThreadLists slice", () => {
	it("toggles a view's thread list and forgets it when the view ends", () => {
		let state = hiddenThreadListsReducer(undefined, threadListToggled("s1"));
		expect(selectThreadListHidden(root(state), "s1")).toBe(true);
		expect(selectThreadListHidden(root(state), "s2")).toBe(false);

		state = hiddenThreadListsReducer(state, threadListToggled("s1"));
		expect(selectThreadListHidden(root(state), "s1")).toBe(false);

		state = hiddenThreadListsReducer(state, threadListToggled("s1"));
		state = hiddenThreadListsReducer(state, viewScopeEnded("s1"));
		expect(state).toEqual({});
	});
});
