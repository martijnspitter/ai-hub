import { translate } from "@/core/i18n/translate";
import type {
	Usage,
	UsageDayViewModel,
	UsageTotals,
	UsageTotalsViewModel,
} from "../types/usage.types";

const money = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" });
const dayFormat = new Intl.DateTimeFormat("en-US", {
	month: "short",
	day: "numeric",
	timeZone: "UTC",
});

/** "812", "1.2k", "81k", "1.2M": a token count short enough for a row. */
export function formatTokens(count: number): string {
	if (count < 1000) {
		return String(count);
	}
	if (count < 999_500) {
		return `${shorten(count / 1000)}k`;
	}
	return `${shorten(count / 1_000_000)}M`;
}

function shorten(value: number): string {
	return value < 10 ? value.toFixed(1).replace(/\.0$/, "") : String(Math.round(value));
}

/** "$0.42", "<$0.01" for a cost too small to show. Only for a cost somebody reported. */
export function formatMoney(usd: number): string {
	if (usd > 0 && usd < 0.01) {
		return "<$0.01";
	}
	return money.format(usd);
}

/**
 * What the reported turns cost. A turn without a reported cost is never a zero: when none reported one the answer is
 * "no cost reported", and when some did the sum says how many turns it leaves out.
 */
export function costLabel(totals: UsageTotals): string {
	if (totals.turns === 0 || totals.turnsWithoutCost >= totals.turns) {
		return translate("usage.cost.none");
	}
	const cost = formatMoney(totals.costUsd);
	return totals.turnsWithoutCost > 0
		? translate("usage.cost.partial", { cost, count: totals.turnsWithoutCost })
		: cost;
}

export function usageTotalsViewModel(totals: UsageTotals): UsageTotalsViewModel {
	const hasCache = totals.cacheReadTokens > 0 || totals.cacheWriteTokens > 0;
	return {
		tokens:
			totals.turns === 0
				? translate("usage.tokens.none")
				: translate("usage.tokens", {
						input: formatTokens(totals.inputTokens),
						output: formatTokens(totals.outputTokens),
					}),
		cache: hasCache
			? translate("usage.cache", {
					read: formatTokens(totals.cacheReadTokens),
					write: formatTokens(totals.cacheWriteTokens),
				})
			: "",
		cost: costLabel(totals),
		turns:
			totals.turns === 1
				? translate("usage.turns.one")
				: translate("usage.turns.other", { count: totals.turns }),
	};
}

/** The usage of one session of your agent, or null when none of its turns was reported in the window. */
export function sessionUsage(usage: Usage | null, sessionId: string): UsageTotals | null {
	return usage?.bySession.find((s) => s.sessionId === sessionId) ?? null;
}

/** The usage of one swarm of your agent, or null when none of its turns was reported in the window. */
export function swarmUsage(usage: Usage | null, swarmId: string): UsageTotals | null {
	return usage?.bySwarm.find((s) => s.swarmId === swarmId) ?? null;
}

function dayLabel(day: string, now: number): string {
	const today = new Date(now).toISOString().slice(0, 10);
	const yesterday = new Date(now - 86_400_000).toISOString().slice(0, 10);
	if (day === today) {
		return translate("usage.day.today");
	}
	if (day === yesterday) {
		return translate("usage.day.yesterday");
	}
	return dayFormat.format(new Date(`${day}T00:00:00Z`));
}

/** One row per UTC day the hub reported, newest first. */
export function usageDaysViewModel(usage: Usage, now: number): UsageDayViewModel[] {
	return usage.byDay.map((day) => ({
		...usageTotalsViewModel(day),
		day: day.day,
		label: dayLabel(day.day, now),
	}));
}
