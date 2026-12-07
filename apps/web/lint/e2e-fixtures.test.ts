import { readdirSync, readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

// Specs must take `test` and `expect` from ./fixtures (it fails a test on an unmocked /v1 call), not from Playwright.
const e2eDir = new URL("../e2e", import.meta.url).pathname;

describe("e2e specs", () => {
	it("import test from the fixture, not from @playwright/test", () => {
		const offenders = readdirSync(e2eDir)
			.filter((file) => file.endsWith(".spec.ts"))
			.filter((file) =>
				/import\s*(?!type\b)\{[^}]*\b(test|expect)\b[^}]*\}\s*from\s*["']@playwright\/test["']/.test(
					readFileSync(`${e2eDir}/${file}`, "utf8"),
				),
			);
		expect(offenders).toEqual([]);
	});
});
