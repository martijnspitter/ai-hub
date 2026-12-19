import { describe, expect, it } from "vitest";
import { createStorageAdapter } from "@/core/adapters/storage.adapter";
import { createAddressedStorageAdapter } from "../addressed-storage.adapter";

function adapter() {
	const items = new Map<string, string>();
	return createAddressedStorageAdapter(
		createStorageAdapter({
			getItem: (key) => items.get(key) ?? null,
			setItem: (key, value) => void items.set(key, value),
			removeItem: (key) => void items.delete(key),
		}),
	);
}

describe("addressed storage adapter", () => {
	it("keeps the handles per conversation", () => {
		const storage = adapter();
		storage.save("spc_a", ["anna/agent", "bob/agent"]);

		expect(storage.load("spc_a")).toEqual(["anna/agent", "bob/agent"]);
		expect(storage.load("spc_b")).toEqual([]);
	});

	it("forgets them when the list is empty", () => {
		const storage = adapter();
		storage.save("spc_a", ["anna/agent"]);
		storage.save("spc_a", []);

		expect(storage.load("spc_a")).toEqual([]);
	});
});
