import { describe, expect, it } from "vitest";
import { createStorageAdapter, type StorageLike } from "@/core/adapters/storage.adapter";
import { createThemeAdapter } from "../theme.adapter";

function setup(stored?: string) {
	const items = new Map<string, string>(stored ? [["ai-hub:theme", stored]] : []);
	const storage: StorageLike = {
		getItem: (key) => items.get(key) ?? null,
		setItem: (key, value) => void items.set(key, value),
		removeItem: (key) => void items.delete(key),
	};
	const target: { dataset: { theme?: string | undefined } } = { dataset: {} };
	return { adapter: createThemeAdapter(createStorageAdapter(storage), target), items, target };
}

describe("theme adapter", () => {
	it("stores a chosen theme under the key the inline script reads, and applies it", () => {
		const { adapter, items, target } = setup();
		adapter.write("dark");
		expect(items.get("ai-hub:theme")).toBe("dark");
		expect(target.dataset.theme).toBe("dark");
		expect(adapter.read()).toBe("dark");
	});

	it("forgets the choice and removes the attribute for system, so the OS decides", () => {
		const { adapter, items, target } = setup("high-contrast");
		expect(adapter.apply()).toBe("high-contrast");
		expect(target.dataset.theme).toBe("high-contrast");
		adapter.write("system");
		expect(items.has("ai-hub:theme")).toBe(false);
		expect(target.dataset.theme).toBeUndefined();
	});

	it("falls back to system for a stored value it doesn't know", () => {
		const { adapter, target } = setup("solarized");
		expect(adapter.read()).toBe("system");
		expect(adapter.apply()).toBe("system");
		expect(target.dataset.theme).toBeUndefined();
	});
});
