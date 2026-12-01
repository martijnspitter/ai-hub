import type { components } from "@/shared/api/schema.gen";

/** One entry of the event log as delivered by `GET /v1/events` (the `data:` of each SSE frame). */
export type HubEvent = components["schemas"]["Event"];

/**
 * The snapshot from `GET /v1/bootstrap`: who you are, your channels and the `seq` the event stream resumes after.
 * Slices seed their projections from it, then apply events (ADR-0018).
 */
export type HubBootstrap = components["schemas"]["Bootstrap"];
