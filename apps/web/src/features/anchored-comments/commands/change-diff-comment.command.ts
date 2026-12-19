import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { diffCommentChanged } from "../store/diff-comments.slice";
import type { DiffCommentChangePayload } from "../types/anchored-comments.types";

/** Local command: one step of choosing what to comment on in a diff, and writing the comment (a selection or a draft change). */
export const ChangeDiffCommentCommand = defineCommand<DiffCommentChangePayload, void>(
	"change_diff_comment",
	"local",
);

export const changeDiffCommentHandler: CommandHandler<
	ReturnType<typeof ChangeDiffCommentCommand>
> = (command, { dispatch }) => {
	dispatch(diffCommentChanged(command.payload));
};
