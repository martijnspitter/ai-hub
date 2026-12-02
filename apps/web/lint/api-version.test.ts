// The web's copy of the API version must match the spec it was built from (packages/api/AGENTS.md).
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { apiVersion } from "../src/shared/api/api-version";

describe("apiVersion", () => {
	it("is info.version of packages/api/openapi.yaml", () => {
		const spec = readFileSync(
			new URL("../../../packages/api/openapi.yaml", import.meta.url),
			"utf8",
		);
		expect(spec.match(/^info:\n(?:[ \t].*\n)*? {2}version: (\S+)$/m)?.[1]).toBe(apiVersion);
	});
});
