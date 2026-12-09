import { translate } from "@/core/i18n/translate";
import { ComposerRepoLineView, ComposerRepoMenuView } from "@/features/repos";
import { Button } from "@/shared/ui/button";
import { Textarea } from "@/shared/ui/textarea";
import { type ComposerProps, useComposer } from "../use-cases/use-composer.use-case";
import { SuggestionsView } from "./suggestions.view";

/**
 * The always-visible composer, full width: enter sends, shift+enter adds a line, @ suggests people and agents. It grows
 * with the text up to about twelve lines, then scrolls.
 */
export function ComposerView(props: ComposerProps) {
	const { viewModel, handlers } = useComposer(props);
	return (
		<form onSubmit={handlers.onSubmit} className="relative flex flex-wrap items-end gap-2">
			<SuggestionsView
				id={viewModel.listboxId}
				label={translate("chat.suggestions")}
				suggestions={viewModel.suggestions}
				onPick={handlers.onPick}
			/>
			{viewModel.repo && (
				<ComposerRepoLineView
					scope={viewModel.listboxId}
					chosen={viewModel.repo.chosen}
					current={viewModel.repo.current}
				/>
			)}
			{viewModel.repo && (
				<ComposerRepoMenuView
					scope={viewModel.listboxId}
					chosen={viewModel.repo.chosen}
					current={viewModel.repo.current}
				/>
			)}
			<Textarea
				caret={viewModel.caretAfterRender}
				aria-label={viewModel.label}
				placeholder={viewModel.label}
				role="combobox"
				aria-expanded={viewModel.suggestions.length > 0}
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
			<Button type="submit" variant="primary" disabled={!viewModel.canSend}>
				{translate("chat.send")}
			</Button>
			{viewModel.answers && (
				<p className="flex basis-full items-center gap-2 text-ink-muted text-xs">
					<span>{viewModel.answers.line}</span>
					<Button type="button" variant="ghost" onClick={handlers.onToggleAnswer}>
						{viewModel.answers.toggleLabel}
					</Button>
				</p>
			)}
		</form>
	);
}
