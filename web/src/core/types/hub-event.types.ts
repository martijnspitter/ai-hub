import type { components } from "@/shared/api/schema.gen";

/**
 * One entry of the event log as delivered by `GET /v1/events` (the `data:` of each SSE frame).
 * Mirrors `components["schemas"]["Event"]` from #9; replace this with that alias once it is generated on main.
 */
export interface HubEvent {
	readonly seq: number;
	readonly id: string;
	readonly type: string;
	readonly occurred_at: string;
	readonly actor: components["schemas"]["Actor"];
	readonly via?: components["schemas"]["Via"];
	readonly subject: string;
	readonly payload: { readonly [key: string]: unknown };
}
