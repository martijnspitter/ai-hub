import type { IEventStreamAdapter } from "@/core/adapters/event-stream.adapter";
import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import type { ISessionAdapter } from "../adapters/session.adapter";

/** operationId `get_bootstrap`. Resolves to whether the browser is signed in. */
export const GetBootstrapCommand = defineCommand<void, boolean>("get_bootstrap", "remote");

/** Seeds the store from the snapshot, then follows the event stream from its `seq` (ADR-0018). */
export function createGetBootstrapHandler(
	adapter: ISessionAdapter,
	eventStream: IEventStreamAdapter,
): CommandHandler<ReturnType<typeof GetBootstrapCommand>> {
	return async (_command, { dispatch }) => {
		const snapshot = await adapter.getBootstrap();
		if (!snapshot) {
			dispatch(signedOut());
			return false;
		}
		dispatch(bootstrapReceived(snapshot));
		eventStream.start(snapshot.seq);
		return true;
	};
}
