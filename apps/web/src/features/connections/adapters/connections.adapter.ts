import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { CreateConnectionInput, OrgConnection } from "../types/connections.types";

type ApiConnection = components["schemas"]["Connection"];

export interface IConnectionsAdapter {
	/** Every connection of the org, newest first (`list_connections`, all pages), with the names of who set them up and revoked them. */
	listConnections(): Promise<OrgConnection[]>;
	/** Connects the org to a service (`create_connection`); it arrives as `connection.created`. */
	createConnection(input: CreateConnectionInput, key: string): Promise<void>;
	/** Revokes a connection (`revoke_connection`); it arrives as `connection.revoked`. */
	revokeConnection(id: string, key: string): Promise<void>;
}

export const ConnectionsAdapterToken = createToken<IConnectionsAdapter>("ConnectionsAdapter");

const PAGE_SIZE = 100;

async function allPages<T>(
	page: (after: string | undefined) => Promise<{ data: T[]; next_cursor?: string | null }>,
): Promise<T[]> {
	const out: T[] = [];
	let after: string | undefined;
	do {
		const result = await page(after);
		out.push(...result.data);
		after = result.next_cursor ?? undefined;
	} while (after);
	return out;
}

function toConnection(
	connection: ApiConnection,
	names: ReadonlyMap<string, string>,
): OrgConnection {
	const nameOf = (id: string) => ({ id, name: names.get(id) ?? "" });
	return {
		id: connection.id,
		kind: connection.kind,
		status: connection.status === "active" ? "active" : "revoked",
		appId: connection.app_id,
		installationId: connection.installation_id,
		workspace: connection.workspace ?? "",
		teams: connection.teams ?? [],
		createdBy: nameOf(connection.created_by),
		createdAt: connection.created_at,
		revokedBy: connection.revoked_by ? nameOf(connection.revoked_by) : null,
		revokedAt: connection.revoked_at ?? null,
		lastDeliveryAt: connection.last_delivery_at ?? null,
		lastRejectedAt: connection.last_rejected_at ?? null,
		lastRejectedReason: connection.last_rejected_reason ?? null,
	};
}

/** The request body of a Connect: only the fields of the kind, numbers as numbers. The secrets leave the browser here and nowhere else. */
function toBody(input: CreateConnectionInput): components["schemas"]["CreateConnectionRequest"] {
	return input.kind === "github"
		? {
				kind: "github",
				app_id: Number(input.appId),
				installation_id: Number(input.installationId),
				private_key: input.privateKey,
				webhook_secret: input.webhookSecret,
			}
		: { kind: "linear", api_key: input.apiKey, webhook_secret: input.webhookSecret };
}

export function createConnectionsAdapter(client: HubApiClient): IConnectionsAdapter {
	const pageQuery = (after: string | undefined) => ({
		params: { query: after ? { limit: PAGE_SIZE, after } : { limit: PAGE_SIZE } },
	});
	return {
		async listConnections() {
			const connections = await allPages((after) =>
				unwrap(client.GET("/admin/connections", pageQuery(after))),
			);
			const users = await allPages((after) => unwrap(client.GET("/users", pageQuery(after))));
			const names = new Map(users.map((user) => [user.id, user.display_name]));
			return connections.map((connection) => toConnection(connection, names));
		},
		async createConnection(input, key) {
			await unwrap(
				client.POST("/admin/connections", {
					params: { header: { "Idempotency-Key": key } },
					body: toBody(input),
				}),
			);
		},
		async revokeConnection(id, key) {
			await unwrap(
				client.POST("/admin/connections/{connection_id}/revoke", {
					params: { path: { connection_id: id }, header: { "Idempotency-Key": key } },
				}),
			);
		},
	};
}
