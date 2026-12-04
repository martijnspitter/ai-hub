import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IThemeAdapter } from "../../adapters/theme.adapter";
import { themeChanged } from "../../store/theme.slice";
import type { ThemePreference } from "../../types/theme.types";
import { CycleThemeCommand, createCycleThemeHandler } from "../cycle-theme.command";

function fakeAdapter(stored: ThemePreference = "system") {
	const written: ThemePreference[] = [];
	const adapter: IThemeAdapter = {
		read: () => stored,
		write: (preference) => void written.push(preference),
		apply: () => stored,
	};
	return { adapter, written };
}

async function run<T>(execute: (dispatch: (action: UnknownAction) => void) => Promise<T> | T) {
	const dispatched: UnknownAction[] = [];
	const result = await execute((action) => dispatched.push(action));
	return { result, dispatched };
}

describe("CycleThemeCommand handler", () => {
	it("CycleThemeCommand moves to the next theme from the stored one and dispatches exactly once", async () => {
		const { adapter, written } = fakeAdapter("dark");
		const { result, dispatched } = await run((dispatch) =>
			createCycleThemeHandler(adapter)(CycleThemeCommand(), { dispatch }),
		);
		expect(result).toBe("high-contrast");
		expect(written).toEqual(["high-contrast"]);
		expect(dispatched).toEqual([themeChanged("high-contrast")]);
	});
});
