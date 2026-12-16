import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IProofAdapter } from "../adapters/proof.adapter";

/**
 * Sends the first message to the person's own agent (a normal message from them, in My agent). Part 2 of #800 makes it a
 * `post_message`; the proof moves on through the event stream, never from here.
 */
export const TestOnboardingCommand = defineCommand<{ body: string }, void>(
	"test_onboarding",
	"remote",
);

export function createTestOnboardingHandler(
	adapter: IProofAdapter,
): CommandHandler<ReturnType<typeof TestOnboardingCommand>> {
	return async (command) => {
		await adapter.sendTestMessage(command.payload.body, idempotencyKeyOf(command));
	};
}
