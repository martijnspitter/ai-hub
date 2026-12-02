import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { sanitize } from "./termsafe.ts";

interface Vector {
	name: string;
	in: string;
	out: string;
}

// Shared with the Go sanitiser's tests, so the bridge and the hub CLI apply the same rules.
const vectors: Vector[] = JSON.parse(
	readFileSync(
		new URL("../../../apps/hub/internal/termsafe/testdata/vectors.json", import.meta.url),
		"utf8",
	),
);

describe("sanitize", () => {
	it("has the shared vectors", () => {
		expect(vectors.length).toBeGreaterThan(0);
	});

	for (const vector of vectors) {
		it(vector.name, () => {
			expect(sanitize(vector.in)).toBe(vector.out);
		});
	}
});
