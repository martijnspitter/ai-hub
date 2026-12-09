import { describe, expect, it } from "vitest";
import { toListContext } from "../list-context";

const base = { scope: "s1", ids: ["a", "b"] };

describe("toListContext", () => {
	it("publishes the list and its order while nothing is selected", () => {
		expect(toListContext({ ...base, selectedId: null, itemContexts: ["inbox-item"] })).toEqual({
			contexts: ["list"],
			data: { listScope: "s1", listIds: "a,b" },
		});
	});

	it("adds the selected item, where enter goes and the item's own contexts and values", () => {
		expect(
			toListContext({
				...base,
				selectedId: "b",
				openPath: "/x",
				itemContexts: ["inbox-item"],
				itemData: { itemId: "b" },
			}),
		).toEqual({
			contexts: ["list", "inbox-item"],
			data: { listScope: "s1", listIds: "a,b", selectedId: "b", openPath: "/x", itemId: "b" },
		});
	});

	it("adds the list-preview context only for a selected item with a side panel", () => {
		const selected = { ...base, selectedId: "b", itemContexts: ["inbox-item"] };
		expect(toListContext(selected).contexts).toEqual(["list", "inbox-item"]);
		expect(toListContext({ ...selected, previewPath: "/agents?panel=b" }).contexts).toEqual([
			"list",
			"list-preview",
			"inbox-item",
		]);
	});

	it("ignores a selection that is no longer in the list", () => {
		expect(
			toListContext({ ...base, selectedId: "gone", itemContexts: ["inbox-item"] }).contexts,
		).toEqual(["list"]);
	});
});
