import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { usageLoaded } from "../../store/usage.slice";
import type { Usage } from "../../types/usage.types";
import { createGetUsageHandler, GetUsageCommand } from "../get-usage.command";

const none = {
	turns: 0,
	inputTokens: 0,
	outputTokens: 0,
	cacheReadTokens: 0,
	cacheWriteTokens: 0,
	costUsd: 0,
	turnsWithoutCost: 0,
};
const usage: Usage = {
	since: "2026-11-28T00:00:00Z",
	until: "2026-12-05T10:40:00Z",
	total: none,
	byDay: [],
	bySession: [],
	bySwarm: [],
};

describe("GetUsageCommand handler", () => {
	it("is the remote get_usage command", () => {
		expect(GetUsageCommand()).toMatchObject({ type: "get_usage", kind: "remote" });
	});

	it("reads the usage and dispatches it once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createGetUsageHandler({ getUsage: async () => usage });
		const result = await handler(GetUsageCommand(), { dispatch: (a) => dispatched.push(a) });
		expect(result).toEqual(usage);
		expect(dispatched).toEqual([usageLoaded(usage)]);
	});
});
