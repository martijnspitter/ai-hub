import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IHubCommandsAdapter } from "../adapters/hub-commands.adapter";

/**
 * operationId `set_command_enabled` (admins, person-only): turns one of the hub's commands off or on for everyone. The
 * switch moves when `command.turned_off` or `command.turned_on` arrives, never from here.
 */
export const SetCommandEnabledCommand = defineCommand<
	{ readonly extensionId: string; readonly commandId: string; readonly enabled: boolean },
	void
>("set_command_enabled", "remote");

export function createSetCommandEnabledHandler(
	adapter: IHubCommandsAdapter,
): CommandHandler<ReturnType<typeof SetCommandEnabledCommand>> {
	return async (command) => {
		const { extensionId, commandId, enabled } = command.payload;
		await adapter.setCommandEnabled(extensionId, commandId, enabled, idempotencyKeyOf(command));
	};
}
