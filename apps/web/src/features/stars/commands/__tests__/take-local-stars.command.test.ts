import { describe, expect, it } from "vitest";
import type { IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createUiPrefsAdapter } from "@/core/adapters/ui-prefs.adapter";
import { createTakeLocalStarsHandler, TakeLocalStarsCommand } from "../take-local-stars.command";

function memory(): IStorageAdapter {
	const data = new Map<string, string>();
	return {
		get: (key) => data.get(key) ?? null,
		set: (key, value) => void data.set(key, value),
		remove: (key) => void data.delete(key),
	};
}

describe("TakeLocalStarsCommand", () => {
	it("is a local command", () => {
		expect(TakeLocalStarsCommand()).toMatchObject({ type: "take_local_stars", kind: "local" });
	});

	it("resolves to the local stars, once, and dispatches nothing", async () => {
		const storage = memory();
		storage.set(
			"ui-prefs",
			JSON.stringify({ starred: ["spc_dev", "ops"], folded: [], unfolded: [] }),
		);
		const handler = createTakeLocalStarsHandler(createUiPrefsAdapter(storage));
		const context = {
			dispatch: () => {
				throw new Error("nothing to dispatch");
			},
		};

		expect(await handler(TakeLocalStarsCommand(), context)).toEqual(["spc_dev", "ops"]);
		expect(await handler(TakeLocalStarsCommand(), context)).toEqual([]);
		expect(storage.get("ui-prefs")).not.toContain("starred");
	});
});
