import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createUiPrefsAdapter } from "@/core/adapters/ui-prefs.adapter";
import { uiPrefsChanged } from "@/core/store/ui-prefs.slice";
import {
	createToggleOverviewSectionsHandler,
	ToggleOverviewSectionsCommand,
} from "../toggle-overview-sections.command";

function memory(): IStorageAdapter {
	const data = new Map<string, string>();
	return {
		get: (key) => data.get(key) ?? null,
		set: (key, value) => void data.set(key, value),
		remove: (key) => void data.delete(key),
	};
}

const all = [
	"thread-panel.progress",
	"thread-panel.decisions",
	"thread-panel.agents",
	"thread-panel.waiting",
	"thread-panel.references",
	"thread-panel.participants",
	"thread-panel.activity",
];

describe("ToggleOverviewSectionsCommand handler (#549)", () => {
	it("folds every section but never the Summary, opens them all again, and leaves other folds alone", () => {
		const prefs = createUiPrefsAdapter(memory());
		prefs.toggleSection("channels");
		const dispatched: UnknownAction[] = [];
		const run = createToggleOverviewSectionsHandler(prefs);
		const context = { dispatch: (a: UnknownAction) => void dispatched.push(a) };

		run(ToggleOverviewSectionsCommand(), context);
		// One is open again by hand: the key folds what is left.
		prefs.toggleSection("thread-panel.agents");
		run(ToggleOverviewSectionsCommand(), context);
		run(ToggleOverviewSectionsCommand(), context);

		const folded = (list: string[]) => uiPrefsChanged({ starred: [], folded: list, unfolded: [] });
		expect(dispatched).toEqual([
			folded(["channels", ...all]),
			folded(["channels", ...all]),
			folded(["channels"]),
		]);
		expect(all).not.toContain("thread-panel.summary");
	});
});
