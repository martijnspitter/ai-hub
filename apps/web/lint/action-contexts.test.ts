/// <reference types="vite/client" />
// Every action registers in one registry, as bootstrap does: a context pair that may overlap (not declared in
// core/actions/action-contexts.ts) must not bind the same keys, so a clash fails here instead of at startup.
import { describe, expect, it } from "vitest";
import { type ActionDefinition, defineAction } from "@/core/actions/action";
import { excludedContexts, excludes } from "@/core/actions/action-contexts";
import { ActionRegistry } from "@/core/actions/action-registry";

const modules = import.meta.glob<Record<string, unknown>>("../src/features/*/actions/*.action.ts", {
	eager: true,
});
const actions = Object.values(modules).flatMap((module) =>
	Object.values(module).flatMap((value) =>
		Array.isArray(value) ? (value as ActionDefinition[]) : [],
	),
);

const ping = () => null;

describe("keybinding contexts", () => {
	it("never bind the same key in two contexts that can be active at once", () => {
		expect(() => new ActionRegistry().register(...actions)).not.toThrow();
	});

	it("are refused the same key unless they are declared to exclude each other", () => {
		const a = defineAction({
			id: "a.run",
			group: "app",
			label: "x" as never,
			where: "alpha",
			keybinding: "x",
			command: ping,
		});
		const b = defineAction({
			id: "b.run",
			group: "app",
			label: "x" as never,
			where: "beta",
			keybinding: "x",
			command: ping,
		});
		expect(() => new ActionRegistry().register(a, b)).toThrow(/conflicts/);
		expect(excludes("alpha", "beta")).toBe(false);
	});

	it("declare exclusions that are symmetric and between two different contexts", () => {
		for (const [a, b] of excludedContexts) {
			expect(a).not.toBe(b);
			expect(excludes(b, a)).toBe(true);
		}
	});
});
