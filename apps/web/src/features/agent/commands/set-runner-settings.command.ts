import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IAgentAdapter } from "../adapters/agent.adapter";

/**
 * operationId `set_runner_settings`. The setting shows when `runner.keep_awake_set` arrives on the event stream,
 * never from here.
 */
export const SetRunnerSettingsCommand = defineCommand<
	{ runnerId: string; keepAwake: boolean },
	void
>("set_runner_settings", "remote");

export function createSetRunnerSettingsHandler(
	adapter: IAgentAdapter,
): CommandHandler<ReturnType<typeof SetRunnerSettingsCommand>> {
	return async (command) => {
		await adapter.setRunnerKeepAwake(
			command.payload.runnerId,
			command.payload.keepAwake,
			idempotencyKeyOf(command),
		);
	};
}
