import { describe, expect, it } from "vitest";
import type { Usage, UsageTotals } from "../../types/usage.types";
import {
	costLabel,
	formatMoney,
	formatTokens,
	sessionUsage,
	swarmUsage,
	usageDaysViewModel,
	usageTotalsViewModel,
} from "../usage.mapper";

const totals = (over: Partial<UsageTotals> = {}): UsageTotals => ({
	turns: 3,
	inputTokens: 162_000,
	outputTokens: 12_800,
	cacheReadTokens: 240_000,
	cacheWriteTokens: 18_000,
	costUsd: 0.84,
	turnsWithoutCost: 0,
	...over,
});

describe("formatTokens", () => {
	it("keeps small counts and shortens large ones", () => {
		expect(formatTokens(0)).toBe("0");
		expect(formatTokens(812)).toBe("812");
		expect(formatTokens(1200)).toBe("1.2k");
		expect(formatTokens(1000)).toBe("1k");
		expect(formatTokens(6400)).toBe("6.4k");
		expect(formatTokens(81_000)).toBe("81k");
		expect(formatTokens(999_600)).toBe("1M");
		expect(formatTokens(1_250_000)).toBe("1.3M");
		expect(formatTokens(42_000_000)).toBe("42M");
	});
});

describe("formatMoney", () => {
	it("shows dollars and cents, and marks a cost below a cent", () => {
		expect(formatMoney(0.42)).toBe("$0.42");
		expect(formatMoney(1234.5)).toBe("$1,234.50");
		expect(formatMoney(0.004)).toBe("<$0.01");
	});
});

describe("costLabel", () => {
	it("shows the sum when every turn reported a cost", () => {
		expect(costLabel(totals())).toBe("$0.84");
	});

	it("never shows a zero for turns that reported no cost", () => {
		expect(costLabel(totals({ costUsd: 0, turnsWithoutCost: 3 }))).toBe("no cost reported");
	});

	it("says how many turns a partial sum leaves out", () => {
		expect(costLabel(totals({ turnsWithoutCost: 2 }))).toBe("$0.84 + 2 without cost");
	});

	it("says nothing was reported for no turn at all", () => {
		expect(costLabel(totals({ turns: 0, costUsd: 0 }))).toBe("no cost reported");
	});
});

describe("usageTotalsViewModel", () => {
	it("formats tokens, cache, cost and turns", () => {
		expect(usageTotalsViewModel(totals())).toEqual({
			tokens: "162k in · 13k out",
			cache: "240k cache read · 18k cache write",
			cost: "$0.84",
			turns: "3 turns",
		});
	});

	it("leaves out a cache that wasn't used and says 1 turn", () => {
		const vm = usageTotalsViewModel(
			totals({ turns: 1, cacheReadTokens: 0, cacheWriteTokens: 0, turnsWithoutCost: 1 }),
		);
		expect(vm).toMatchObject({ cache: "", turns: "1 turn", cost: "no cost reported" });
	});

	it("says no usage was reported for no turn", () => {
		expect(usageTotalsViewModel(totals({ turns: 0 })).tokens).toBe("No usage reported");
	});
});

const usage: Usage = {
	since: "2026-11-28T00:00:00Z",
	until: "2026-12-05T10:40:00Z",
	total: totals(),
	byDay: [
		{ ...totals(), day: "2026-12-05" },
		{ ...totals(), day: "2026-12-04" },
		{ ...totals(), day: "2026-12-01" },
	],
	bySession: [{ ...totals(), sessionId: "ses_1", threadId: "msg_1", harness: "pi" }],
	bySwarm: [{ ...totals(), swarmId: "swm_1" }],
};

describe("usage lookups", () => {
	it("finds a session's and a swarm's usage, or null", () => {
		expect(sessionUsage(usage, "ses_1")).toMatchObject({ turns: 3 });
		expect(sessionUsage(usage, "ses_9")).toBeNull();
		expect(sessionUsage(null, "ses_1")).toBeNull();
		expect(swarmUsage(usage, "swm_1")).toMatchObject({ turns: 3 });
		expect(swarmUsage(usage, "swm_9")).toBeNull();
	});
});

describe("usageDaysViewModel", () => {
	it("labels today, yesterday and older days in UTC", () => {
		const rows = usageDaysViewModel(usage, Date.parse("2026-12-05T23:30:00Z"));
		expect(rows.map((r) => r.label)).toEqual(["Today", "Yesterday", "Dec 1"]);
		expect(rows[0]?.cost).toBe("$0.84");
	});
});
