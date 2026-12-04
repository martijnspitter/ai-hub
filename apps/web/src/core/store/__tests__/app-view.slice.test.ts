import { describe, expect, it } from "vitest";
import { appViewChanged, appViewReducer } from "../app-view.slice";

describe("app view slice", () => {
	it("starts in view and follows what the adapter reports", () => {
		let state = appViewReducer(undefined, { type: "init" });
		expect(state).toEqual({ inView: true });

		state = appViewReducer(state, appViewChanged(false));
		expect(state.inView).toBe(false);

		state = appViewReducer(state, appViewChanged(true));
		expect(state.inView).toBe(true);
	});
});
