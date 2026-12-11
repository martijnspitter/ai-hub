import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IConnectionsAdapter } from "../adapters/connections.adapter";
import {
	type ConnectionKind,
	type CreateConnectionInput,
	connectionKinds,
} from "../types/connections.types";

/**
 * operationId `create_connection` (admins, person-only). The connection appears when `connection.created` arrives on the
 * event stream, never from here. The payload holds secrets: nothing logs it, and the command spy records the type only.
 */
export const CreateConnectionCommand = defineCommand<CreateConnectionInput, void>(
	"create_connection",
	"remote",
);

export function createCreateConnectionHandler(
	adapter: IConnectionsAdapter,
): CommandHandler<ReturnType<typeof CreateConnectionCommand>> {
	return async (command) => {
		await adapter.createConnection(command.payload, idempotencyKeyOf(command));
	};
}

/** The service `value` names, or null: Connect and the Connect dialog only know the services the hub has an adapter for. */
export function connectionKindOf(value: string | undefined): ConnectionKind | null {
	return connectionKinds.find((kind) => kind === value) ?? null;
}
