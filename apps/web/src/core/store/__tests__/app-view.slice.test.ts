import { describe, expect, it } from "vitest";
import { appViewChanged, appViewReducer, longAbsenceMs } from "../app-view.slice";

const report = (state: ReturnType<typeof appViewReducer>, inView: boolean, at: number) =>
	appViewReducer(state, appViewChanged({ inView, at }));

describe("app view slice", () => {
	it("starts in view and follows what the adapter reports", () => {
		let state = appViewReducer(undefined, { type: "init" });
		expect(state).toEqual({ inView: true, leftAt: null, longAbsences: 0 });

		state = report(state, false, 100);
		expect(state).toMatchObject({ inView: false, leftAt: 100 });

		state = report(state, true, 200);
		expect(state).toMatchObject({ inView: true, leftAt: null });
	});

	it("counts a return only after a long absence", () => {
		let state = appViewReducer(undefined, { type: "init" });
		state = report(report(state, false, 0), true, longAbsenceMs - 1);
		expect(state.longAbsences).toBe(0);

		state = report(report(state, false, 1_000_000), true, 1_000_000 + longAbsenceMs);
		expect(state.longAbsences).toBe(1);
	});

	it("measures from when the app first left view, not from a later blur", () => {
		let state = appViewReducer(undefined, { type: "init" });
		state = report(state, false, 0);
		state = report(state, false, longAbsenceMs); // still out of view: leftAt stays
		state = report(state, true, longAbsenceMs + 1);
		expect(state.longAbsences).toBe(1);
	});
});
