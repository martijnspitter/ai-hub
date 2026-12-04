import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IThemeAdapter } from "../../adapters/theme.adapter";
import { themeChanged } from "../../store/theme.slice";
import type { ThemePreference } from "../../types/theme.types";
import { createSetThemeHandler, SetThemeCommand } from "../set-theme.command";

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

describe("SetThemeCommand handler", () => {
	it("SetThemeCommand stores the theme and dispatches exactly once", async () => {
		const { adapter, written } = fakeAdapter();
		const { result, dispatched } = await run((dispatch) =>
			createSetThemeHandler(adapter)(SetThemeCommand({ preference: "dark" }), { dispatch }),
		);
		expect(result).toBe("dark");
		expect(written).toEqual(["dark"]);
		expect(dispatched).toEqual([themeChanged("dark")]);
	});
	it("SetThemeCommand takes an unknown theme as system", async () => {
		const { adapter, written } = fakeAdapter("dark");
		const { dispatched } = await run((dispatch) =>
			createSetThemeHandler(adapter)(SetThemeCommand({ preference: "neon" }), { dispatch }),
		);
		expect(written).toEqual(["system"]);
		expect(dispatched).toEqual([themeChanged("system")]);
	});
});
