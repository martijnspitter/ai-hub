import { defineAction } from "@/core/actions/action";
import { CopySessionTailCommand } from "../commands/copy-session-tail.command";

/**
 * `session.copyTailCommand` copies `hub session tail <ses_…> --follow` for a session of your own agent (`sessionId`; `runnerName`
 * is where to run it, when known). The context exists only on your agent's sessions (#413).
 */
export const sessionTailActions = [
	defineAction({
		id: "session.copyTailCommand",
		group: "agent",
		label: "actions.session.copyTailCommand",
		where: "own-session",
		keybinding: "c",
		command: ({ data }) =>
			data.sessionId
				? CopySessionTailCommand({ sessionId: data.sessionId, runnerName: data.runnerName ?? "" })
				: null,
	}),
];
