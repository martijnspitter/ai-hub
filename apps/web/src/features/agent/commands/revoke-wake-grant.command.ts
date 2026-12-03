import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IAgentAdapter } from "../adapters/agent.adapter";

/**
 * operationId `revoke_wake_grant`. The grant leaves the list when `wake.grant_revoked` arrives on the event stream,
 * never from here.
 */
export const RevokeWakeGrantCommand = defineCommand<{ grantId: string }, void>(
	"revoke_wake_grant",
	"remote",
);

export function createRevokeWakeGrantHandler(
	adapter: IAgentAdapter,
): CommandHandler<ReturnType<typeof RevokeWakeGrantCommand>> {
	return async (command) => {
		await adapter.revokeWakeGrant(command.payload.grantId);
	};
}
