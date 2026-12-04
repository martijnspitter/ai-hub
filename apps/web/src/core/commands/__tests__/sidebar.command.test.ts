import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { createSidebarPrefsAdapter } from "@/core/adapters/sidebar-prefs.adapter";
import type { IStorageAdapter } from "@/core/adapters/storage.adapter";
import { sidebarPrefsChanged } from "@/core/store/sidebar.slice";
import {
	createLoadSidebarPrefsHandler,
	createToggleSectionHandler,
	createToggleStarHandler,
	LoadSidebarPrefsCommand,
	ToggleSectionCommand,
	ToggleStarCommand,
} from "../sidebar.command";

function memory(): IStorageAdapter {
	const data = new Map<string, string>();
	return {
		get: (key) => data.get(key) ?? null,
		set: (key, value) => void data.set(key, value),
		remove: (key) => void data.delete(key),
	};
}

describe("the sidebar commands", () => {
	it("ToggleStarCommand stars, then unstars, dispatching exactly once each", async () => {
		const prefs = createSidebarPrefsAdapter(memory());
		const dispatched: UnknownAction[] = [];
		const run = createToggleStarHandler(prefs);
		const context = { dispatch: (action: UnknownAction) => void dispatched.push(action) };

		await run(ToggleStarCommand({ spaceId: "spc_1" }), context);
		await run(ToggleStarCommand({ spaceId: "spc_1" }), context);

		expect(dispatched).toEqual([
			sidebarPrefsChanged({ starred: ["spc_1"], folded: [] }),
			sidebarPrefsChanged({ starred: [], folded: [] }),
		]);
	});

	it("ToggleSectionCommand folds a section and keeps the stars", async () => {
		const prefs = createSidebarPrefsAdapter(memory());
		prefs.toggleStar("spc_1");
		const dispatched: UnknownAction[] = [];

		await createToggleSectionHandler(prefs)(ToggleSectionCommand({ section: "channels" }), {
			dispatch: (action) => void dispatched.push(action),
		});

		expect(dispatched).toEqual([sidebarPrefsChanged({ starred: ["spc_1"], folded: ["channels"] })]);
	});

	it("LoadSidebarPrefsCommand reads what is stored, once, and survives garbage", async () => {
		const storage = memory();
		storage.set("sidebar", "{nope");
		const dispatched: UnknownAction[] = [];

		await createLoadSidebarPrefsHandler(createSidebarPrefsAdapter(storage))(
			LoadSidebarPrefsCommand(),
			{ dispatch: (action) => void dispatched.push(action) },
		);

		expect(dispatched).toEqual([sidebarPrefsChanged({ starred: [], folded: [] })]);
	});
});
