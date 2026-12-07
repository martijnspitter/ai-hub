import { describe, expect, it } from "vitest";
import {
	type CommandViewDefinition,
	CommandViewRegistry,
	defineCommandView,
} from "../command-view";

const view = (id: string): CommandViewDefinition =>
	defineCommandView({
		id,
		title: "commandCentre.view.search",
		placeholder: "search.placeholder",
		source: "local",
		states: {
			empty: "commandCentre.empty",
			loading: "search.loading",
			failed: "search.failed",
		},
		useItems: () => ({ state: "ready", items: [] }),
	});

describe("CommandViewRegistry", () => {
	it("returns a registered view by id, and lists them in order", () => {
		const registry = new CommandViewRegistry().register(view("a.one"), view("a.two"));
		expect(registry.get("a.two")?.id).toBe("a.two");
		expect(registry.get("missing")).toBeUndefined();
		expect(registry.all().map((entry) => entry.id)).toEqual(["a.one", "a.two"]);
	});

	it("throws on a duplicate id", () => {
		const registry = new CommandViewRegistry().register(view("a.one"));
		expect(() => registry.register(view("a.one"))).toThrow(/already registered/);
	});
});
