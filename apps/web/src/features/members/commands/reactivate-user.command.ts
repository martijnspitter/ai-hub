import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IMembersAdapter } from "../adapters/members.adapter";

/** operationId `reactivate_user` (admins, person-only). The row moves back when `user.reactivated` arrives. */
export const ReactivateUserCommand = defineCommand<{ readonly id: string }, void>(
	"reactivate_user",
	"remote",
);

export function createReactivateUserHandler(
	adapter: IMembersAdapter,
): CommandHandler<ReturnType<typeof ReactivateUserCommand>> {
	return async (command) => {
		await adapter.reactivateUser(command.payload.id, idempotencyKeyOf(command));
	};
}
