import type { IEventStreamAdapter } from "@/core/adapters/event-stream.adapter";
import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { signedOut } from "@/core/store/session";
import type { ISessionAdapter } from "../adapters/session.adapter";

/** operationId `delete_session`: signs out, stops following the event stream and forgets what it projected. */
export const DeleteSessionCommand = defineCommand<void, void>("delete_session", "remote");

export function createDeleteSessionHandler(
	adapter: ISessionAdapter,
	eventStream: IEventStreamAdapter,
): CommandHandler<ReturnType<typeof DeleteSessionCommand>> {
	return async (_command, { dispatch }) => {
		await adapter.deleteSession();
		eventStream.stop();
		dispatch(signedOut());
	};
}
