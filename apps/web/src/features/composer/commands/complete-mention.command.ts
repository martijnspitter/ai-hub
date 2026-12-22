import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IComposerEditorAdapter } from "../adapters/composer-editor.adapter";

/**
 * Local command: a suggestion was picked, so the mention or command being typed (the last `length` characters before the
 * caret) becomes `text` (`@anna `). The editor reports the new text itself, which changes the draft.
 */
export const CompleteMentionCommand = defineCommand<
	{ readonly scope: string; readonly length: number; readonly text: string },
	void
>("complete_mention", "local");

export function createCompleteMentionHandler(
	editors: IComposerEditorAdapter,
): CommandHandler<ReturnType<typeof CompleteMentionCommand>> {
	return (command) => {
		const { scope, length, text } = command.payload;
		editors.replaceBeforeCaret(scope, length, text);
	};
}
