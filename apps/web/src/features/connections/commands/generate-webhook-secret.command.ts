import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IConnectionInputAdapter } from "../adapters/connection-input.adapter";
import { connectionDraftChanged } from "../store/connections.slice";

/** Local command: fills the draft's webhook secret with a random one, for the admin to paste into the service too. */
export const GenerateWebhookSecretCommand = defineCommand<{ readonly scope: string }, void>(
	"generate_webhook_secret",
	"local",
);

export function createGenerateWebhookSecretHandler(
	input: IConnectionInputAdapter,
): CommandHandler<ReturnType<typeof GenerateWebhookSecretCommand>> {
	return (command, { dispatch }) => {
		dispatch(
			connectionDraftChanged({
				scope: command.payload.scope,
				change: { webhookSecret: input.generateSecret() },
			}),
		);
	};
}
