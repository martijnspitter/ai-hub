import { describe, expect, it } from "vitest";
import { createStorageAdapter } from "@/core/adapters/storage.adapter";
import { createDraftStorageAdapter } from "../draft-storage.adapter";

function memory() {
	const data = new Map<string, string>();
	return createStorageAdapter({
		getItem: (key) => data.get(key) ?? null,
		setItem: (key, value) => void data.set(key, value),
		removeItem: (key) => void data.delete(key),
	});
}

describe("draft storage adapter", () => {
	it("keeps text per key and forgets it when it is emptied", () => {
		const drafts = createDraftStorageAdapter(memory());
		drafts.save("a", "hello");
		drafts.save("b", "other");
		expect(drafts.load("a")).toBe("hello");
		expect(drafts.load("b")).toBe("other");

		drafts.save("a", "");
		expect(drafts.load("a")).toBe("");
		expect(drafts.load("b")).toBe("other");
	});
});
