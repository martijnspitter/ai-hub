import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IThemeAdapter } from "../../adapters/theme.adapter";
import { themeChanged } from "../../store/theme.slice";
import type { ThemePreference } from "../../types/theme.types";
import { createLoadThemeHandler, LoadThemeCommand } from "../load-theme.command";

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

describe("LoadThemeCommand handler", () => {
	it("LoadThemeCommand puts the stored theme in the store, dispatching exactly once", async () => {
		const { adapter, written } = fakeAdapter("light");
		const { dispatched } = await run((dispatch) =>
			createLoadThemeHandler(adapter)(LoadThemeCommand(), { dispatch }),
		);
		expect(written).toEqual([]);
		expect(dispatched).toEqual([themeChanged("light")]);
	});
});
