import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IMembersAdapter } from "../adapters/members.adapter";
import type { MemberRole } from "../types/members.types";

/** operationId `set_user_role` (admins, person-only). The row changes when `user.role_changed` arrives, never from here. */
export const SetUserRoleCommand = defineCommand<
	{ readonly id: string; readonly role: MemberRole },
	void
>("set_user_role", "remote");

export function createSetUserRoleHandler(
	adapter: IMembersAdapter,
): CommandHandler<ReturnType<typeof SetUserRoleCommand>> {
	return async (command) => {
		await adapter.setUserRole(command.payload.id, command.payload.role, idempotencyKeyOf(command));
	};
}
