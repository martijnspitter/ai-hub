import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { ISessionAdapter } from "../adapters/session.adapter";
import type { DevLoginInput } from "../types/session.types";

/** operationId `create_dev_session`. The session's state arrives with the next bootstrap, not from here. */
export const CreateDevSessionCommand = defineCommand<DevLoginInput, void>(
	"create_dev_session",
	"remote",
);

export function createCreateDevSessionHandler(
	adapter: ISessionAdapter,
): CommandHandler<ReturnType<typeof CreateDevSessionCommand>> {
	return async (command) => {
		await adapter.createDevSession(command.payload);
	};
}
