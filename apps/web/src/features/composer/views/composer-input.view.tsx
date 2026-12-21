import type { ChangeEventHandler, KeyboardEventHandler, ReactEventHandler } from "react";
import { Textarea } from "@/shared/ui/textarea";
import type { ComposerInputViewModel } from "../types/composer.types";

export interface ComposerInputHandlers {
	readonly onChange: ChangeEventHandler<HTMLTextAreaElement>;
	readonly onSelect: ReactEventHandler<HTMLTextAreaElement>;
	readonly onKeyDown: KeyboardEventHandler<HTMLTextAreaElement>;
}

/**
 * The one place the composer draws what is being typed: a growing textarea that is also the combobox of the `@` and `/`
 * suggestions. The Markdown editor of #820 replaces what this view renders, taking the same view model and handlers,
 * and nothing around it changes.
 */
export function ComposerInputView({
	viewModel,
	handlers,
}: {
	viewModel: ComposerInputViewModel;
	handlers: ComposerInputHandlers;
}) {
	return (
		<Textarea
			caret={viewModel.caretAfterRender}
			aria-label={viewModel.label}
			placeholder={viewModel.label}
			role="combobox"
			aria-expanded={viewModel.expanded}
			aria-controls={viewModel.listboxId}
			aria-autocomplete="list"
			aria-activedescendant={viewModel.activeId}
			rows={2}
			grow
			disabled={viewModel.disabled}
			value={viewModel.text}
			onChange={handlers.onChange}
			onSelect={handlers.onSelect}
			onKeyDown={handlers.onKeyDown}
			className="max-h-72 min-h-12 flex-1 resize-none rounded-control border border-line bg-surface px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-focus"
		/>
	);
}
