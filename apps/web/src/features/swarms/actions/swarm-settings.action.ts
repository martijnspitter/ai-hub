import { defineAction } from "@/core/actions/action";
import { SetSwarmSettingsCommand } from "../commands/set-swarm-settings.command";

/**
 * `swarmSettings.save` saves the owner's change to how their agent's swarms run: only the fields that changed are in
 * the context's data (`model`, `subAgentModel`, `maxSubAgents`).
 */
export const swarmSettingsActions = [
	defineAction({
		id: "swarmSettings.save",
		group: "agent",
		label: "actions.swarmSettings.save",
		where: "global",
		command: ({ data }) =>
			data.model === undefined &&
			data.subAgentModel === undefined &&
			data.maxSubAgents === undefined
				? null
				: SetSwarmSettingsCommand({
						change: {
							...(data.model !== undefined ? { model: data.model } : {}),
							...(data.subAgentModel !== undefined ? { subAgentModel: data.subAgentModel } : {}),
							...(data.maxSubAgents !== undefined
								? { maxSubAgents: Number(data.maxSubAgents) }
								: {}),
						},
					}),
	}),
];
