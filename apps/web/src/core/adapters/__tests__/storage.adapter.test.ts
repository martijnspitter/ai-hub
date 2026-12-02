import { describe, expect, it } from "vitest";
import { createStorageAdapter, type StorageLike } from "../storage.adapter";

function memoryStorage(): StorageLike & { items: Map<string, string> } {
	const items = new Map<string, string>();
	return {
		items,
		getItem: (key) => items.get(key) ?? null,
		setItem: (key, value) => {
			items.set(key, value);
		},
		removeItem: (key) => {
			items.delete(key);
		},
	};
}

describe("storage adapter", () => {
	it("namespaces keys", () => {
		const storage = memoryStorage();
		const adapter = createStorageAdapter(storage);

		adapter.set("draft", "hello");

		expect(storage.items.get("ai-hub:draft")).toBe("hello");
		expect(adapter.get("draft")).toBe("hello");
		adapter.remove("draft");
		expect(adapter.get("draft")).toBeNull();
	});

	it("never throws when storage is unavailable or full", () => {
		const broken: StorageLike = {
			getItem: () => {
				throw new Error("SecurityError");
			},
			setItem: () => {
				throw new Error("QuotaExceededError");
			},
			removeItem: () => {
				throw new Error("SecurityError");
			},
		};

		for (const adapter of [createStorageAdapter(broken), createStorageAdapter(null)]) {
			expect(() => adapter.set("k", "v")).not.toThrow();
			expect(() => adapter.remove("k")).not.toThrow();
			expect(adapter.get("k")).toBeNull();
		}
	});
});
