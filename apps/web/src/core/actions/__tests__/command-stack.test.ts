import { describe, expect, it } from "vitest";
import {
	emptyStack,
	escapeStack,
	openStack,
	pop,
	push,
	setAccessory,
	setQuery,
	top,
} from "../command-stack";

describe("the command centre's navigation stack", () => {
	it("starts at the root, or in a view when opened with one", () => {
		expect(emptyStack.entries).toEqual([]);
		expect(openStack("search", "migration")).toEqual({
			entries: [{ view: "search", accessory: null }],
			query: "migration",
			floor: 1,
		});
		expect(openStack(null).entries).toEqual([]);
	});

	it("pushes a view and carries the typed text over, or takes the one given", () => {
		const typed = setQuery(emptyStack, "mig");
		expect(push(typed, "search").query).toBe("mig");
		expect(push(typed, "search", "in:#dev").query).toBe("in:#dev");
		expect(push(typed, "search").entries.map((entry) => entry.view)).toEqual(["search"]);
	});

	it("pops one view and keeps the text, whatever it became meanwhile", () => {
		const pushed = push(setQuery(emptyStack, "mig"), "search");
		const refined = setQuery(pushed, "migration in:#dev");
		expect(pop(refined)).toEqual({ entries: [], query: "migration in:#dev", floor: 0 });
		expect(pop(emptyStack)).toEqual(emptyStack);
	});

	it("stacks views and keeps an accessory choice per view", () => {
		const two = push(push(emptyStack, "a"), "b");
		const chosen = setAccessory(two, "dev");
		expect(top(chosen)).toEqual({ view: "b", accessory: "dev" });
		expect(pop(chosen).entries).toEqual([{ view: "a", accessory: null }]);
		expect(setAccessory(emptyStack, "dev")).toEqual(emptyStack);
	});

	it("Esc pops while there is a view, and closes at the root", () => {
		const pushed = push(emptyStack, "search");
		expect(escapeStack(pushed)).toEqual({ stack: emptyStack, close: false });
		expect(escapeStack(emptyStack)).toEqual({ stack: emptyStack, close: true });
		// Opened straight into a view there is no root to come back to: Esc closes from the view.
		const direct = openStack("search");
		expect(escapeStack(direct)).toEqual({ stack: direct, close: true });
		expect(escapeStack(push(direct, "more"))).toEqual({ stack: direct, close: false });
	});
});

describe("a form view's param", () => {
	it("is carried by the push that opened the view, and absent otherwise", () => {
		const form = push(emptyStack, "extensions.arguments", "", "acme-flow/gate");
		expect(top(form)).toEqual({
			view: "extensions.arguments",
			accessory: null,
			param: "acme-flow/gate",
		});
		expect(top(push(emptyStack, "search"))).toEqual({ view: "search", accessory: null });
	});
});
