import { defineAction } from "@/core/actions/action";
import { StopThreadSessionCommand } from "../commands/stop-thread-session.command";

/** `session.stop` asks for a session of your agent (`sessionId`) to stop: a running turn is asked to. */
export const workSessionActions = [
	defineAction({
		id: "session.stop",
		label: "actions.session.stop",
		where: "work-session",
		keybinding: "shift+x",
		command: ({ data }) =>
			data.sessionId ? StopThreadSessionCommand({ sessionId: data.sessionId }) : null,
	}),
];
