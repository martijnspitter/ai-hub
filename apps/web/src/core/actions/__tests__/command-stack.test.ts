import { describe, expect, it } from "vitest";
import {
	back,
	emptyStack,
	escapeStack,
	openStack,
	push,
	setAccessory,
	setQuery,
	top,
} from "../command-stack";

describe("the command centre's navigation stack", () => {
	it("starts at the root, or in a view on top of the root when opened with one (no floor, #687)", () => {
		expect(emptyStack.entries).toEqual([]);
		expect(openStack("search", "migration")).toEqual({
			entries: [{ view: "search", accessory: null, below: "" }],
			query: "migration",
		});
		expect(openStack(null).entries).toEqual([]);
	});

	it("pushes a view and carries the typed text over, or takes the one given", () => {
		const typed = setQuery(emptyStack, "mig");
		expect(push(typed, "search").query).toBe("mig");
		expect(push(typed, "search", "in:#dev").query).toBe("in:#dev");
		expect(push(typed, "search").entries.map((entry) => entry.view)).toEqual(["search"]);
	});

	it("goes back one view: the text of the view left is dropped, the view below gets back the text it had", () => {
		const pushed = push(setQuery(emptyStack, "mig"), "search");
		const refined = setQuery(pushed, "migration in:#dev");
		expect(back(refined)).toEqual({ entries: [], query: "mig" });
		expect(back(emptyStack)).toEqual(emptyStack);
		// Opened straight into a view, the root under it starts empty.
		expect(back(openStack("search", "migration"))).toEqual({ entries: [], query: "" });
	});

	it("stacks views and keeps an accessory choice per view", () => {
		const two = push(push(emptyStack, "a"), "b");
		const chosen = setAccessory(two, "dev");
		expect(top(chosen)).toEqual({ view: "b", accessory: "dev", below: "" });
		expect(back(chosen).entries).toEqual([{ view: "a", accessory: null, below: "" }]);
		expect(setAccessory(emptyStack, "dev")).toEqual(emptyStack);
	});

	it("Esc goes back while there is a view, and closes at the root", () => {
		const pushed = push(emptyStack, "search");
		expect(escapeStack(pushed)).toEqual({ stack: emptyStack, close: false });
		expect(escapeStack(emptyStack)).toEqual({ stack: emptyStack, close: true });
		// Opened straight into a view, the root is under it: Esc reaches the root, then closes.
		const direct = openStack("search", "mig");
		expect(escapeStack(direct)).toEqual({ stack: { entries: [], query: "" }, close: false });
		expect(escapeStack(push(direct, "more"))).toEqual({ stack: direct, close: false });
	});
});

describe("a form view's param", () => {
	it("is carried by the push that opened the view, and absent otherwise", () => {
		const form = push(emptyStack, "extensions.arguments", "", "acme-flow/gate");
		expect(top(form)).toEqual({
			view: "extensions.arguments",
			accessory: null,
			below: "",
			param: "acme-flow/gate",
		});
		expect(top(push(emptyStack, "search"))).toEqual({ view: "search", accessory: null, below: "" });
	});
});
