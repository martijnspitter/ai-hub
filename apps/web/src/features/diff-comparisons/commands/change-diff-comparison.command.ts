import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { diffComparisonChanged } from "../store/diff-comparisons.slice";
import type { DiffComparisonChangePayload } from "../types/diff-comparison.types";

/** Local command: one change to what a diff on screen keeps about comparing it (the picker open, the hub's last refusal). */
export const ChangeDiffComparisonCommand = defineCommand<DiffComparisonChangePayload, void>(
	"change_diff_comparison",
	"local",
);

export const changeDiffComparisonHandler: CommandHandler<
	ReturnType<typeof ChangeDiffComparisonCommand>
> = (command, { dispatch }) => {
	dispatch(diffComparisonChanged(command.payload));
};
