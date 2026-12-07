import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { ISessionAdapter } from "../adapters/session.adapter";

/**
 * operationId `set_me` (person-only): changes your display name. `version` is your `user.version`, the `If-Match`; a
 * stale one is 412 `user_version_mismatch`. The name changes in the store when `user.profile_updated` arrives on the
 * event stream, never from here.
 */
export const SetMeCommand = defineCommand<{ displayName: string; version: number }, void>(
	"set_me",
	"remote",
);

export function createSetMeHandler(
	adapter: ISessionAdapter,
): CommandHandler<ReturnType<typeof SetMeCommand>> {
	return async (command) => {
		await adapter.setMe(
			command.payload.displayName,
			command.payload.version,
			idempotencyKeyOf(command),
		);
	};
}
