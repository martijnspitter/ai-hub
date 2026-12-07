import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createUiPrefsAdapter } from "@/core/adapters/ui-prefs.adapter";
import { uiPrefsChanged } from "@/core/store/ui-prefs.slice";
import {
	createLoadUiPrefsHandler,
	createToggleSectionHandler,
	createToggleStarHandler,
	LoadUiPrefsCommand,
	ToggleSectionCommand,
	ToggleStarCommand,
} from "../ui-prefs.command";

function memory(): IStorageAdapter {
	const data = new Map<string, string>();
	return {
		get: (key) => data.get(key) ?? null,
		set: (key, value) => void data.set(key, value),
		remove: (key) => void data.delete(key),
	};
}

describe("the ui-prefs commands", () => {
	it("ToggleStarCommand stars, then unstars, dispatching exactly once each", async () => {
		const prefs = createUiPrefsAdapter(memory());
		const dispatched: UnknownAction[] = [];
		const run = createToggleStarHandler(prefs);
		const context = { dispatch: (action: UnknownAction) => void dispatched.push(action) };

		await run(ToggleStarCommand({ spaceId: "spc_1" }), context);
		await run(ToggleStarCommand({ spaceId: "spc_1" }), context);

		expect(dispatched).toEqual([
			uiPrefsChanged({ starred: ["spc_1"], folded: [] }),
			uiPrefsChanged({ starred: [], folded: [] }),
		]);
	});

	it("ToggleSectionCommand folds a section and keeps the stars", async () => {
		const prefs = createUiPrefsAdapter(memory());
		prefs.toggleStar("spc_1");
		const dispatched: UnknownAction[] = [];

		await createToggleSectionHandler(prefs)(ToggleSectionCommand({ section: "channels" }), {
			dispatch: (action) => void dispatched.push(action),
		});

		expect(dispatched).toEqual([uiPrefsChanged({ starred: ["spc_1"], folded: ["channels"] })]);
	});

	it("LoadUiPrefsCommand reads what is stored, once, and survives garbage", async () => {
		const storage = memory();
		storage.set("ui-prefs", "{nope");
		const dispatched: UnknownAction[] = [];

		await createLoadUiPrefsHandler(createUiPrefsAdapter(storage))(LoadUiPrefsCommand(), {
			dispatch: (action) => void dispatched.push(action),
		});

		expect(dispatched).toEqual([uiPrefsChanged({ starred: [], folded: [] })]);
	});

	it("moves what the sidebar stored under its old key, once", () => {
		const storage = memory();
		storage.set("sidebar", JSON.stringify({ starred: ["spc_1"], folded: ["channels"] }));
		const prefs = createUiPrefsAdapter(storage);

		expect(prefs.read()).toEqual({ starred: ["spc_1"], folded: ["channels"] });
		expect(storage.get("sidebar")).toBeNull();
		expect(storage.get("ui-prefs")).toBe(
			JSON.stringify({ starred: ["spc_1"], folded: ["channels"] }),
		);
		expect(prefs.read()).toEqual({ starred: ["spc_1"], folded: ["channels"] });
	});
});
