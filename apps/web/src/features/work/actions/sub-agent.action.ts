import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { ChangeStopConfirmationCommand } from "../commands/change-stop-confirmation.command";
import { StopSubAgentCommand } from "../commands/stop-sub-agent.command";

/**
 * Stopping a sub-agent (#450): `subAgent.choose` opens the `work.subAgentsToStop` view; its `↵` is
 * `subAgent.confirmStop` (`swarmId`, `number`, `label`), which asks in a dialog. `subAgent.stop` (`swarmId`, `number`)
 * is the confirmation, and `shift+x` on the selected sub-agent (the overview publishes it while its row has focus).
 */
export const subAgentActions = [
	defineAction({
		id: "subAgent.choose",
		group: "agent",
		label: "actions.subAgent.choose",
		where: "global",
		command: () => OpenCommandViewCommand({ view: "work.subAgentsToStop" }),
	}),
	defineAction({
		id: "subAgent.confirmStop",
		group: "agent",
		label: "actions.subAgent.confirmStop",
		where: "global",
		command: ({ data }) =>
			data.swarmId && data.number
				? ChangeStopConfirmationCommand({
						confirmation: {
							kind: "subAgent",
							swarmId: data.swarmId,
							number: Number(data.number),
							label: data.label ?? "",
						},
					})
				: null,
	}),
	defineAction({
		id: "subAgent.stop",
		group: "agent",
		label: "actions.subAgent.stop",
		where: "sub-agent",
		keybinding: "shift+x",
		command: ({ data }) =>
			data.swarmId && data.number
				? StopSubAgentCommand({ swarmId: data.swarmId, number: Number(data.number) })
				: null,
	}),
];
