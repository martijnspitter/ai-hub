import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { diffViewChanged } from "../store/diff-views.slice";
import type { DiffViewChangePayload } from "../types/diff.types";

/** Local command: one change to what a person did to a diff in this browser (viewed, shown anyway, the hunk). */
export const ChangeDiffViewCommand = defineCommand<DiffViewChangePayload, void>(
	"change_diff_view",
	"local",
);

export const changeDiffViewHandler: CommandHandler<ReturnType<typeof ChangeDiffViewCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(diffViewChanged(command.payload));
};
