import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { appViewChanged } from "@/core/store/app-view.slice";
import { type AppViewPage, startAppViewAdapter } from "../app-view.adapter";

function fakePage() {
	const state = { visible: true, focused: true, callbacks: new Set<() => void>() };
	const page: AppViewPage = {
		get visibilityState() {
			return state.visible ? "visible" : "hidden";
		},
		hasFocus: () => state.focused,
		onChange(callback) {
			state.callbacks.add(callback);
			return () => state.callbacks.delete(callback);
		},
	};
	const change = (next: { visible?: boolean; focused?: boolean }) => {
		Object.assign(state, next);
		for (const callback of state.callbacks) {
			callback();
		}
	};
	return { page, change, state };
}

describe("startAppViewAdapter", () => {
	it("reports the state now and only when it changes, until stopped", () => {
		const { page, change, state } = fakePage();
		const dispatched: UnknownAction[] = [];

		let clock = 1000;
		const stop = startAppViewAdapter(
			(action) => dispatched.push(action),
			page,
			() => clock,
		);
		clock = 2000;
		change({ focused: false });
		change({ visible: false }); // still not in view: nothing new to report
		clock = 3000;
		change({ visible: true, focused: true });

		expect(dispatched).toEqual([
			appViewChanged({ inView: true, at: 1000 }),
			appViewChanged({ inView: false, at: 2000 }),
			appViewChanged({ inView: true, at: 3000 }),
		]);

		stop();
		expect(state.callbacks.size).toBe(0);
	});
});
