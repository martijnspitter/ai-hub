import { defineAction } from "@/core/actions/action";
import { CopySessionTailCommand } from "../commands/copy-session-tail.command";
import { OpenSessionViewCommand } from "../commands/open-session-view.command";

/**
 * A session of your own agent (`where: "own-session"`, #413) has `sessionId`, `runnerName` (where to run a command, when
 * known) and `viewers`: the viewers its runner reports (`rex`, comma-separated; "" without one, #706). With a viewer
 * "Watch live" is offered and replaces "Copy terminal command"; without, nothing changes.
 *
 * `session.copyTailCommand` copies `hub session tail <ses_…> --follow`.
 * `session.watch` asks the runner to open that tail in its viewer (`open_session_view`).
 */
export const sessionTailActions = [
	defineAction({
		id: "session.copyTailCommand",
		group: "agent",
		label: "actions.session.copyTailCommand",
		where: "own-session",
		keybinding: "c",
		command: ({ data }) =>
			data.sessionId && !data.viewers
				? CopySessionTailCommand({ sessionId: data.sessionId, runnerName: data.runnerName ?? "" })
				: null,
	}),
	defineAction({
		id: "session.watch",
		group: "agent",
		label: "actions.session.watch",
		where: "own-session",
		keybinding: "w",
		command: ({ data }) =>
			data.sessionId && data.viewers
				? OpenSessionViewCommand({ sessionId: data.sessionId, runnerName: data.runnerName ?? "" })
				: null,
	}),
];
