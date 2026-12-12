import { describe, expect, it } from "vitest";
import { startThemeSwitchAdapter, type ThemeSwitchPage } from "../theme-switch.adapter";

function fakePage() {
	const state = {
		holding: [] as boolean[],
		callbacks: new Set<() => void>(),
		painted: [] as (() => void)[],
	};
	const page: ThemeSwitchPage = {
		onThemeChange(callback) {
			state.callbacks.add(callback);
			return () => state.callbacks.delete(callback);
		},
		setHolding: (holding) => void state.holding.push(holding),
		afterPaint: (callback) => void state.painted.push(callback),
	};
	const changeTheme = () => {
		for (const callback of state.callbacks) {
			callback();
		}
	};
	const paint = () => {
		for (const callback of state.painted.splice(0)) {
			callback();
		}
	};
	return { page, state, changeTheme, paint };
}

describe("startThemeSwitchAdapter", () => {
	it("holds transitions from a theme change until the page has painted it", () => {
		const { page, state, changeTheme, paint } = fakePage();
		startThemeSwitchAdapter(page);
		expect(state.holding).toEqual([]);

		changeTheme();
		expect(state.holding).toEqual([true]);
		paint();
		expect(state.holding).toEqual([true, false]);
	});

	it("holds once for changes before the paint, and again for the next change", () => {
		const { page, state, changeTheme, paint } = fakePage();
		startThemeSwitchAdapter(page);

		changeTheme();
		changeTheme();
		expect(state.holding).toEqual([true]);
		expect(state.painted).toHaveLength(1);
		paint();
		changeTheme();
		paint();
		expect(state.holding).toEqual([true, false, true, false]);
	});

	it("stops watching when stopped", () => {
		const { page, state, changeTheme } = fakePage();
		const stop = startThemeSwitchAdapter(page);
		stop();
		changeTheme();
		expect(state.holding).toEqual([]);
	});
});
