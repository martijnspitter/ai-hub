import type { IEventStreamAdapter } from "@/core/adapters/event-stream.adapter";
import type { ISignOutHooks } from "@/core/adapters/sign-out-hooks.adapter";
import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { signedOut } from "@/core/store/session";
import type { ISessionAdapter } from "../adapters/session.adapter";

/** operationId `delete_session`: first lets features undo what needs the session (push subscriptions), then signs out, stops following the event stream and forgets what it projected. */
export const DeleteSessionCommand = defineCommand<void, void>("delete_session", "remote");

export function createDeleteSessionHandler(
	adapter: ISessionAdapter,
	eventStream: IEventStreamAdapter,
	hooks: ISignOutHooks,
): CommandHandler<ReturnType<typeof DeleteSessionCommand>> {
	return async (_command, { dispatch }) => {
		await hooks.run();
		await adapter.deleteSession();
		eventStream.stop();
		dispatch(signedOut());
	};
}
