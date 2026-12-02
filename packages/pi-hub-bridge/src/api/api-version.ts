import { readFileSync } from "node:fs";

/**
 * The API version this bridge speaks: `info.version` of packages/api/openapi.yaml, sent as `Hub-Client-Version`. Bump it with
 * the spec (packages/api/AGENTS.md); api-version.test.ts fails until they match.
 */
export const apiVersion = "0.1.2";

/** This package's version, from its package.json: releases stamp the hub's version into it (README, Versions). */
export const bridgeVersion = packageVersion();

function packageVersion(): string {
	try {
		const pkg = JSON.parse(
			readFileSync(new URL("../../package.json", import.meta.url), "utf8"),
		) as {
			version?: unknown;
		};
		return typeof pkg.version === "string" ? pkg.version : "unknown";
	} catch {
		return "unknown";
	}
}
