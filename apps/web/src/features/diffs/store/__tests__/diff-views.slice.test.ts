import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { diffViewChanged, diffViewsReducer, selectDiffView } from "../diff-views.slice";

const root = (state: ReturnType<typeof diffViewsReducer>) => ({ diffViews: state });

describe("diffViews slice", () => {
	it("starts with nothing viewed and nothing shown", () => {
		expect(selectDiffView(root({}), "art_1")).toEqual({ viewed: [], shown: [] });
	});

	it("marks a file viewed and unmarks it on the second toggle, by diff", () => {
		const marked = diffViewsReducer(
			{},
			diffViewChanged({ diffId: "art_1", change: { kind: "toggleViewed", path: "a.ts" } }),
		);
		expect(selectDiffView(root(marked), "art_1").viewed).toEqual(["a.ts"]);
		expect(selectDiffView(root(marked), "art_2").viewed).toEqual([]);

		const unmarked = diffViewsReducer(
			marked,
			diffViewChanged({ diffId: "art_1", change: { kind: "toggleViewed", path: "a.ts" } }),
		);
		expect(selectDiffView(root(unmarked), "art_1").viewed).toEqual([]);
	});

	it("shows a collapsed file once, however often it is asked", () => {
		const change = diffViewChanged({
			diffId: "art_1",
			change: { kind: "show", path: "pnpm-lock.yaml" },
		});
		const shown = diffViewsReducer(diffViewsReducer({}, change), change);
		expect(selectDiffView(root(shown), "art_1").shown).toEqual(["pnpm-lock.yaml"]);
	});

	it("forgets everything on sign-out", () => {
		const marked = diffViewsReducer(
			{},
			diffViewChanged({ diffId: "art_1", change: { kind: "toggleViewed", path: "a.ts" } }),
		);
		expect(diffViewsReducer(marked, signedOut())).toEqual({});
	});
});
