import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type SwarmSettingsDraftChange, swarmSettingsDraftChanged } from "../store/swarms.slice";

/** Local command: the owner typed into the swarm settings form. */
export const ChangeSwarmSettingsDraftCommand = defineCommand<SwarmSettingsDraftChange, void>(
	"change_swarm_settings_draft",
	"local",
);

export const changeSwarmSettingsDraftHandler: CommandHandler<
	ReturnType<typeof ChangeSwarmSettingsDraftCommand>
> = (command, { dispatch }) => {
	dispatch(swarmSettingsDraftChanged(command.payload));
};
