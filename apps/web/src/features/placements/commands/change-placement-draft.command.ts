import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type PlacementDraftChange, placementDraftChanged } from "../store/placements.slice";

/** Local command: a row's mode or folder was changed and not saved yet (`change: null` drops the draft). */
export const ChangePlacementDraftCommand = defineCommand<PlacementDraftChange, void>(
	"change_placement_draft",
	"local",
);

export const changePlacementDraftHandler: CommandHandler<
	ReturnType<typeof ChangePlacementDraftCommand>
> = (command, { dispatch }) => {
	dispatch(placementDraftChanged(command.payload));
};
