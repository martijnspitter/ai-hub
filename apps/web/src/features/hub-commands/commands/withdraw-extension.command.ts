import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IHubCommandsAdapter } from "../adapters/hub-commands.adapter";

/**
 * operationId `withdraw_extension` (admins, person-only): takes an offered extension off the hub. It leaves the list when
 * `extension.withdrawn` arrives, never from here.
 */
export const WithdrawExtensionCommand = defineCommand<{ readonly extensionId: string }, void>(
	"withdraw_extension",
	"remote",
);

export function createWithdrawExtensionHandler(
	adapter: IHubCommandsAdapter,
): CommandHandler<ReturnType<typeof WithdrawExtensionCommand>> {
	return async (command) => {
		await adapter.withdrawExtension(command.payload.extensionId, idempotencyKeyOf(command));
	};
}
