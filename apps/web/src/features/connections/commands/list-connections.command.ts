import { defineReadCommand } from "@/core/commands/read-command";
import type { IConnectionsAdapter } from "../adapters/connections.adapter";
import { connectionsLoaded } from "../store/connections.slice";

/** operationId `list_connections` (admins): the org's connections, active and revoked, what Settings → Hub → Connections shows. */
export const ListConnectionsCommand = defineReadCommand({
	type: "list_connections",
	read: (a: IConnectionsAdapter) => a.listConnections(),
	store: connectionsLoaded,
});
