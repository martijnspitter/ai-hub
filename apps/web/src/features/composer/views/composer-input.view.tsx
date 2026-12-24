import { markdownEditorLabels } from "@/core/i18n/markdown-editor-labels";
import { MarkdownEditor, type MarkdownEditorHandle } from "@/shared/ui/markdown-editor";
import type { ComposerInputViewModel } from "../types/composer.types";

export interface ComposerInputHandlers {
	readonly onChange: (markdown: string) => void;
	/** `↵` outside a code block, and `⌘↵` anywhere. */
	readonly onSend: () => void;
	readonly onCaretText: (caret: { text: string; atStart: boolean }) => void;
	/** The open suggestions take their keys first: true when one did. */
	readonly onKeyDownCapture: (event: KeyboardEvent) => boolean;
	readonly onEditor: (editor: MarkdownEditorHandle | null) => void;
}

/**
 * The one place the composer draws what is being typed: the Markdown editor (ADR-0040) that is also the combobox of the
 * `@` and `/` suggestions. The value is the Markdown string of the draft; it grows to about twelve lines.
 */
export function ComposerInputView({
	viewModel,
	handlers,
}: {
	viewModel: ComposerInputViewModel;
	handlers: ComposerInputHandlers;
}) {
	return (
		<MarkdownEditor
			value={viewModel.text}
			onChange={handlers.onChange}
			onSubmit={handlers.onSend}
			onCaretText={handlers.onCaretText}
			onKeyDownCapture={handlers.onKeyDownCapture}
			label={viewModel.label}
			labels={markdownEditorLabels()}
			placeholder={viewModel.label}
			disabled={viewModel.disabled}
			toolbar
			aria={{
				role: "combobox",
				"aria-expanded": viewModel.expanded,
				"aria-controls": viewModel.listboxId,
				"aria-autocomplete": "list",
				"aria-activedescendant": viewModel.activeId,
				"aria-invalid": viewModel.tooLongId !== undefined,
				"aria-describedby": viewModel.tooLongId,
			}}
			handle={handlers.onEditor}
			className="min-w-0 flex-1"
		/>
	);
}
