import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { apiVersion, bridgeVersion } from "./api-version.ts";

describe("versions", () => {
	it("speaks info.version of packages/api/openapi.yaml", () => {
		const spec = readFileSync(new URL("../../../api/openapi.yaml", import.meta.url), "utf8");
		expect(spec.match(/^info:\n(?:[ \t].*\n)*? {2}version: (\S+)$/m)?.[1]).toBe(apiVersion);
	});

	it("reads its own version from package.json", () => {
		const pkg = JSON.parse(readFileSync(new URL("../../package.json", import.meta.url), "utf8"));
		expect(bridgeVersion).toBe(pkg.version);
	});
});
