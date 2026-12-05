import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { Usage, UsageTotals } from "../types/usage.types";

type ApiUsage = components["schemas"]["Usage"];
type ApiTotals = components["schemas"]["UsageTotals"];

export interface IUsageAdapter {
	/** What your agent's sessions used over the last seven days (`get_usage`). */
	getUsage(): Promise<Usage>;
}

export const UsageAdapterToken = createToken<IUsageAdapter>("UsageAdapter");

const toTotals = (t: ApiTotals): UsageTotals => ({
	turns: t.turns,
	inputTokens: t.input_tokens,
	outputTokens: t.output_tokens,
	cacheReadTokens: t.cache_read_tokens,
	cacheWriteTokens: t.cache_write_tokens,
	costUsd: t.cost_usd,
	turnsWithoutCost: t.turns_without_cost,
});

const toUsage = (u: ApiUsage): Usage => ({
	since: u.since,
	until: u.until,
	total: toTotals(u.total),
	byDay: u.by_day.map((d) => ({ ...toTotals(d), day: d.day })),
	bySession: u.by_session.map((s) => ({
		...toTotals(s),
		sessionId: s.session_id,
		threadId: s.thread_id,
		harness: s.harness,
	})),
	bySwarm: u.by_swarm.map((s) => ({ ...toTotals(s), swarmId: s.swarm_id })),
});

export function createUsageAdapter(client: HubApiClient): IUsageAdapter {
	return {
		async getUsage() {
			return toUsage(await unwrap(client.GET("/usage", { params: { query: {} } })));
		},
	};
}
