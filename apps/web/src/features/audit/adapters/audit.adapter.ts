import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { AuditEntry, AuditPage } from "../types/audit.types";

type ApiEvent = components["schemas"]["Event"];

export interface IAuditAdapter {
	/** One page of the admin audit log, newest first (`list_audit_log`), of one kind or of all. */
	listAuditLog(type: string | null, after: string | null): Promise<AuditPage>;
}

export const AuditAdapterToken = createToken<IAuditAdapter>("AuditAdapter");

const toEntry = (e: ApiEvent): AuditEntry => ({
	id: e.id,
	type: e.type,
	occurredAt: e.occurred_at,
	actor: { id: e.actor.id, handle: e.actor.handle, displayName: e.actor.display_name },
	credential: e.via?.credential ?? null,
	harness: e.via?.harness ?? null,
	subject: e.subject,
	payload: e.payload,
});

export function createAuditAdapter(client: HubApiClient): IAuditAdapter {
	return {
		async listAuditLog(type, after) {
			const page = await unwrap(
				client.GET("/admin/audit", {
					params: { query: { ...(type ? { type } : {}), ...(after ? { after } : {}) } },
				}),
			);
			return { entries: page.data.map(toEntry), nextCursor: page.next_cursor ?? null };
		},
	};
}
