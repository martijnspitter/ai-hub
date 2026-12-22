import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { FormatKind } from "@/shared/ui/markdown-editor";
import type { IComposerEditorAdapter } from "../adapters/composer-editor.adapter";

/**
 * Local command: format what is selected in a composer (bold, a list, a link …, ADR-0040 decision 6). The key, the
 * toolbar's button and the command centre run the same one; the editor writes the Markdown.
 */
export const FormatDraftCommand = defineCommand<
	{ readonly scope: string; readonly kind: FormatKind },
	void
>("format_draft", "local");

export function createFormatDraftHandler(
	editors: IComposerEditorAdapter,
): CommandHandler<ReturnType<typeof FormatDraftCommand>> {
	return (command) => {
		editors.format(command.payload.scope, command.payload.kind);
	};
}
