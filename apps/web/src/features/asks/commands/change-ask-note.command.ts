import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type AskNoteChange, askNoteChanged } from "../store/ask-notes.slice";

/**
 * Local command (#406): the person opened the "Add a note" field of an ask or typed into it. A draft command, as in
 * the composer: the note is sent with the answer (`answer_ask`), not by itself.
 */
export const ChangeAskNoteCommand = defineCommand<AskNoteChange, void>("change_ask_note", "local");

export const changeAskNoteHandler: CommandHandler<ReturnType<typeof ChangeAskNoteCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(askNoteChanged(command.payload));
};
