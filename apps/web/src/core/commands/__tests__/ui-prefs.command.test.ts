import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createUiPrefsAdapter } from "@/core/adapters/ui-prefs.adapter";
import { uiPrefsChanged } from "@/core/store/ui-prefs.slice";
import {
	createLoadUiPrefsHandler,
	createShowChannelThreadsHandler,
	createToggleSectionHandler,
	LoadUiPrefsCommand,
	ShowChannelThreadsCommand,
	ToggleSectionCommand,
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
	it("ToggleSectionCommand folds a section and keeps the stars", async () => {
		const prefs = createUiPrefsAdapter(memory());
		const dispatched: UnknownAction[] = [];

		await createToggleSectionHandler(prefs)(ToggleSectionCommand({ section: "channels" }), {
			dispatch: (action) => void dispatched.push(action),
		});

		expect(dispatched).toEqual([uiPrefsChanged({ folded: ["channels"], unfolded: [] })]);
	});

	it("ShowChannelThreadsCommand shows a channel's threads, once, and hides them again (#553)", async () => {
		const prefs = createUiPrefsAdapter(memory());
		const dispatched: UnknownAction[] = [];
		const run = createShowChannelThreadsHandler(prefs);
		const context = { dispatch: (action: UnknownAction) => void dispatched.push(action) };

		await run(ShowChannelThreadsCommand({ channelId: "spc_dev", unfolded: true }), context);
		await run(ShowChannelThreadsCommand({ channelId: "spc_dev", unfolded: true }), context);
		await run(ShowChannelThreadsCommand({ channelId: "spc_ops", unfolded: true }), context);
		await run(ShowChannelThreadsCommand({ channelId: "spc_dev", unfolded: false }), context);

		expect(dispatched).toEqual([
			uiPrefsChanged({ folded: [], unfolded: ["spc_dev"] }),
			uiPrefsChanged({ folded: [], unfolded: ["spc_dev"] }),
			uiPrefsChanged({ folded: [], unfolded: ["spc_dev", "spc_ops"] }),
			uiPrefsChanged({ folded: [], unfolded: ["spc_ops"] }),
		]);
	});

	it("LoadUiPrefsCommand reads what is stored, once, and survives garbage", async () => {
		const storage = memory();
		storage.set("ui-prefs", "{nope");
		const dispatched: UnknownAction[] = [];

		await createLoadUiPrefsHandler(createUiPrefsAdapter(storage))(LoadUiPrefsCommand(), {
			dispatch: (action) => void dispatched.push(action),
		});

		expect(dispatched).toEqual([uiPrefsChanged({ folded: [], unfolded: [] })]);
	});

	it("moves what the sidebar stored under its old key, once", () => {
		const storage = memory();
		storage.set("sidebar", JSON.stringify({ folded: ["channels"], unfolded: [] }));
		const prefs = createUiPrefsAdapter(storage);

		expect(prefs.read()).toEqual({ folded: ["channels"], unfolded: [] });
		expect(storage.get("sidebar")).toBeNull();
		expect(storage.get("ui-prefs")).toBe(JSON.stringify({ folded: ["channels"], unfolded: [] }));
		expect(prefs.read()).toEqual({ folded: ["channels"], unfolded: [] });
	});

	describe("the stars an older version kept (#663)", () => {
		it("takeStars hands them over once and leaves none in storage", () => {
			const storage = memory();
			storage.set(
				"sidebar",
				JSON.stringify({ starred: ["spc_1", "dev"], folded: ["channels"], unfolded: [] }),
			);
			const prefs = createUiPrefsAdapter(storage);

			expect(prefs.takeStars()).toEqual(["spc_1", "dev"]);
			expect(prefs.takeStars()).toEqual([]);
			expect(JSON.parse(storage.get("ui-prefs") ?? "null")).toEqual({
				folded: ["channels"],
				unfolded: [],
			});
			expect(storage.get("sidebar")).toBeNull();
		});

		it("a fold before the move loses none of them", () => {
			const storage = memory();
			storage.set("ui-prefs", JSON.stringify({ starred: ["spc_1"], folded: [], unfolded: [] }));
			const prefs = createUiPrefsAdapter(storage);

			prefs.toggleSection("direct");

			expect(prefs.read()).toEqual({ folded: ["direct"], unfolded: [] });
			expect(prefs.takeStars()).toEqual(["spc_1"]);
			expect(prefs.read()).toEqual({ folded: ["direct"], unfolded: [] });
		});

		it("takes nothing from a browser that has none, and stores none", () => {
			const storage = memory();
			const prefs = createUiPrefsAdapter(storage);

			expect(prefs.takeStars()).toEqual([]);
			prefs.setUnfolded("spc_dev", true);
			expect(storage.get("ui-prefs")).toBe(JSON.stringify({ folded: [], unfolded: ["spc_dev"] }));
		});
	});
});
