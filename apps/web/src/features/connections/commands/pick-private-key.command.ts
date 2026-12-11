import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IConnectionInputAdapter } from "../adapters/connection-input.adapter";
import { connectionDraftChanged } from "../store/connections.slice";

/** Local command: the admin picked the GitHub App's `.pem` file; its text becomes the draft's private key. */
export const PickPrivateKeyCommand = defineCommand<
	{ readonly scope: string; readonly file: Blob },
	void
>("pick_private_key", "local");

export function createPickPrivateKeyHandler(
	input: IConnectionInputAdapter,
): CommandHandler<ReturnType<typeof PickPrivateKeyCommand>> {
	return async (command, { dispatch }) => {
		const privateKey = await input.readTextFile(command.payload.file);
		dispatch(connectionDraftChanged({ scope: command.payload.scope, change: { privateKey } }));
	};
}
