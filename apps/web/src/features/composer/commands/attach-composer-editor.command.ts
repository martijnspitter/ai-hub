import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { MarkdownEditorHandle } from "@/shared/ui/markdown-editor";
import type { IComposerEditorAdapter } from "../adapters/composer-editor.adapter";

/** Local command: the Markdown editor of a composer mounted (its handle) or unmounted (null), for the commands that act on it. */
export const AttachComposerEditorCommand = defineCommand<
	{ readonly scope: string; readonly editor: MarkdownEditorHandle | null },
	void
>("attach_composer_editor", "local");

export function createAttachComposerEditorHandler(
	editors: IComposerEditorAdapter,
): CommandHandler<ReturnType<typeof AttachComposerEditorCommand>> {
	return (command) => {
		editors.attach(command.payload.scope, command.payload.editor);
	};
}
