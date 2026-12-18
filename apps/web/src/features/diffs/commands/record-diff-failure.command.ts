import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { diffReadFailed } from "../store/diffs.slice";
import type { DiffReadFailure } from "../types/diff.types";

/** Local command: the hub refused a read of a diff; its problem code is what the view explains it with. */
export const RecordDiffFailureCommand = defineCommand<DiffReadFailure, void>(
	"record_diff_failure",
	"local",
);

export const recordDiffFailureHandler: CommandHandler<
	ReturnType<typeof RecordDiffFailureCommand>
> = (command, { dispatch }) => {
	dispatch(diffReadFailed(command.payload));
};
