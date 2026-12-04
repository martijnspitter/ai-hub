import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IWorkAdapter } from "../adapters/work.adapter";

/**
 * operationId `stop_swarm`, with `sub_agent`: you stop one sub-agent of your agent's swarm (the swarm itself is your
 * agent's to stop). Nothing is predicted: `swarm.sub_agent_stop_requested` tells the overview to read the work again.
 */
export const StopSubAgentCommand = defineCommand<
	{ readonly swarmId: string; readonly number: number },
	void
>("stop_swarm", "remote");

export function createStopSubAgentHandler(
	adapter: IWorkAdapter,
): CommandHandler<ReturnType<typeof StopSubAgentCommand>> {
	return (command) =>
		adapter.stopSubAgent(
			command.payload.swarmId,
			command.payload.number,
			idempotencyKeyOf(command),
		);
}
