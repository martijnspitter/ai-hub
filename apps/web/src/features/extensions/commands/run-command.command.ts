import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IExtensionsAdapter } from "../adapters/extensions.adapter";
import type { RunCommandRequest } from "../types/extensions.types";

const argPrefix = "arg.";

/** The key an argument has in an action's context (strings only): `arg.<id>`. */
export function runArgKey(argumentId: string): string {
	return argPrefix + argumentId;
}

/**
 * operationId `run_command`: queues an invocation of an extension's command for your agent, in a thread. Nothing is
 * applied here: the invocation's life arrives as `command.invoked`, `command.started` and `command.finished`.
 */
export const RunCommandCommand = defineCommand<RunCommandRequest, void>("run_command", "remote");

export function createRunCommandHandler(
	adapter: IExtensionsAdapter,
): CommandHandler<ReturnType<typeof RunCommandCommand>> {
	return async (command) => {
		await adapter.runCommand(command.payload, idempotencyKeyOf(command));
	};
}

/**
 * The run an action's context describes (`extensionId`, `commandId`, `threadId` and each argument as `arg.<id>`); null
 * when it names no command. `thread` is "" when none is on screen: the action says a command needs one.
 */
export function runCommandOf(
	data: Readonly<Record<string, string>>,
): ReturnType<typeof RunCommandCommand> | null {
	const { extensionId, commandId, threadId } = data;
	if (!extensionId || !commandId) {
		return null;
	}
	return RunCommandCommand({
		extensionId,
		commandId,
		thread: threadId ?? "",
		args: Object.fromEntries(
			Object.entries(data)
				.filter(([key]) => key.startsWith(argPrefix))
				.map(([key, value]) => [key.slice(argPrefix.length), value]),
		),
	});
}
