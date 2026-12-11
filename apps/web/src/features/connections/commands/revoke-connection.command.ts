import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IConnectionsAdapter } from "../adapters/connections.adapter";

/** operationId `revoke_connection` (admins, person-only). It shows as revoked when `connection.revoked` arrives. */
export const RevokeConnectionCommand = defineCommand<{ readonly id: string }, void>(
	"revoke_connection",
	"remote",
);

export function createRevokeConnectionHandler(
	adapter: IConnectionsAdapter,
): CommandHandler<ReturnType<typeof RevokeConnectionCommand>> {
	return async (command) => {
		await adapter.revokeConnection(command.payload.id, idempotencyKeyOf(command));
	};
}
