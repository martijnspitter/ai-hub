import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type DraftChange, draftChanged } from "../store/drafts.slice";

/** Local command: the person typed into a composer, moved its caret or picked a suggestion. */
export const ChangeDraftCommand = defineCommand<DraftChange, void>("change_draft", "local");

export const changeDraftHandler: CommandHandler<ReturnType<typeof ChangeDraftCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(draftChanged(command.payload));
};
