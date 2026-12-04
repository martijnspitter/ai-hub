import { describe, expect, it } from "vitest";
import {
	moveSelection,
	selectionChanged,
	selectionReducer,
	selectSelectedId,
} from "../selection.slice";
import { viewScopeEnded } from "../view-scope";

const ids = ["a", "b", "c"];
const selected = (state: ReturnType<typeof selectionReducer>, scope = "s") =>
	selectSelectedId({ selection: state }, scope);

describe("moveSelection", () => {
	it("starts at the first item when nothing is selected, in either direction", () => {
		expect(moveSelection(null, "next", ids)).toBe("a");
		expect(moveSelection(null, "previous", ids)).toBe("a");
	});

	it("steps and stops at the ends", () => {
		expect(moveSelection("a", "next", ids)).toBe("b");
		expect(moveSelection("c", "next", ids)).toBe("c");
		expect(moveSelection("b", "previous", ids)).toBe("a");
		expect(moveSelection("a", "previous", ids)).toBe("a");
	});

	it("jumps to the ends and treats a vanished item as nothing selected", () => {
		expect(moveSelection("b", "first", ids)).toBe("a");
		expect(moveSelection("a", "last", ids)).toBe("c");
		expect(moveSelection("gone", "next", ids)).toBe("a");
	});

	it("sets only an item that is in the list, and is null for an empty list", () => {
		expect(moveSelection("a", "set", ids, "c")).toBe("c");
		expect(moveSelection("a", "set", ids, "zzz")).toBe("a");
		expect(moveSelection("a", "next", [])).toBeNull();
	});
});

describe("selection slice", () => {
	it("keeps one selection per view scope and clears it", () => {
		let state = selectionReducer(undefined, selectionChanged({ scope: "s", move: "next", ids }));
		state = selectionReducer(state, selectionChanged({ scope: "t", move: "last", ids }));
		expect(selected(state, "s")).toBe("a");
		expect(selected(state, "t")).toBe("c");

		state = selectionReducer(state, selectionChanged({ scope: "s", move: "clear", ids }));
		expect(selected(state, "s")).toBeNull();
		expect(selected(state, "t")).toBe("c");
	});

	it("drops a scope's selection when the view ends", () => {
		let state = selectionReducer(undefined, selectionChanged({ scope: "s", move: "first", ids }));
		state = selectionReducer(state, viewScopeEnded("s"));
		expect(selected(state)).toBeNull();
	});
});
