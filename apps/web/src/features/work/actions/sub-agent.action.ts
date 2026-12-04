import { defineAction } from "@/core/actions/action";
import { StopSubAgentCommand } from "../commands/stop-sub-agent.command";

/** On the selected sub-agent (the overview publishes it while its row has focus): `swarmId` and `number`. */
export const subAgentActions = [
	defineAction({
		id: "subAgent.stop",
		label: "actions.subAgent.stop",
		where: "sub-agent",
		keybinding: "shift+x",
		command: ({ data }) =>
			data.swarmId && data.number
				? StopSubAgentCommand({ swarmId: data.swarmId, number: Number(data.number) })
				: null,
	}),
];
