import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { ChangeStopConfirmationCommand } from "../commands/change-stop-confirmation.command";
import { StopThreadSessionCommand } from "../commands/stop-thread-session.command";

/**
 * Stopping a session of your agent (#450, the drill-down): `session.choose` opens the command centre in the
 * `work.sessionsToStop` view; its `↵` is `session.confirmStop` (`sessionId`, `label`), which asks in a dialog; the
 * dialog's Cancel is `stop.dismiss` (`dismiss`: "true"); its confirmation, and `shift+x` on a selected session, are `session.stop` (`sessionId`): a running turn is asked to.
 */
export const workSessionActions = [
	defineAction({
		id: "session.choose",
		group: "agent",
		label: "actions.session.choose",
		where: "global",
		command: () => OpenCommandViewCommand({ view: "work.sessionsToStop" }),
	}),
	defineAction({
		id: "session.confirmStop",
		group: "agent",
		label: "actions.session.confirmStop",
		where: "global",
		command: ({ data }) =>
			data.sessionId
				? ChangeStopConfirmationCommand({
						confirmation: { kind: "session", sessionId: data.sessionId, label: data.label ?? "" },
					})
				: null,
	}),
	defineAction({
		id: "stop.dismiss",
		group: "agent",
		label: "actions.stop.dismiss",
		where: "global",
		command: ({ data }) =>
			data.dismiss === "true" ? ChangeStopConfirmationCommand({ confirmation: null }) : null,
	}),
	defineAction({
		id: "session.stop",
		group: "agent",
		label: "actions.session.stop",
		where: "work-session",
		keybinding: "shift+x",
		command: ({ data }) =>
			data.sessionId ? StopThreadSessionCommand({ sessionId: data.sessionId }) : null,
	}),
];
