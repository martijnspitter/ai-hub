import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IMembersAdapter } from "../adapters/members.adapter";

/** operationId `deactivate_user` (admins, person-only). The row moves to Deactivated when `user.deactivated` arrives. */
export const DeactivateUserCommand = defineCommand<{ readonly id: string }, void>(
	"deactivate_user",
	"remote",
);

export function createDeactivateUserHandler(
	adapter: IMembersAdapter,
): CommandHandler<ReturnType<typeof DeactivateUserCommand>> {
	return async (command) => {
		await adapter.deactivateUser(command.payload.id, idempotencyKeyOf(command));
	};
}
