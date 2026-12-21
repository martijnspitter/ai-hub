import { translate } from "@/core/i18n/translate";
import { AddressedChipsView } from "@/features/addressed";
import { ScheduledLineView, ScheduleLaterView } from "@/features/scheduled-messages";
import { Button } from "@/shared/ui/button";
import { SplitButton } from "@/shared/ui/split-button";
import { SuggestionsList } from "@/shared/ui/suggestions-list";
import { Textarea } from "@/shared/ui/textarea";
import { type ComposerProps, useComposer } from "../use-cases/use-composer.use-case";

/**
 * The always-visible composer, full width: enter sends, shift+enter adds a line, @ suggests people and agents. It grows
 * with the text up to about twelve lines, then scrolls.
 */
export function ComposerView(props: ComposerProps) {
	const { viewModel, handlers } = useComposer(props);
	return (
		<form onSubmit={handlers.onSubmit} className="relative flex flex-wrap items-end gap-2">
			<SuggestionsList
				id={viewModel.listboxId}
				label={translate("chat.suggestions")}
				suggestions={viewModel.suggestions}
				onPick={handlers.onPick}
			/>
			<AddressedChipsView viewModel={viewModel.addressed} onRemove={handlers.onRemoveAddressed} />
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
			<ScheduleLaterView
				scope={viewModel.later.scope}
				where={viewModel.later.where}
				canSchedule={viewModel.later.canSchedule}
				onConfirm={handlers.onSchedule}
			/>
			<SplitButton
				type="submit"
				variant="primary"
				disabled={!viewModel.canSend}
				menu={viewModel.sendMenu}
			>
				{translate("chat.send")}
			</SplitButton>
			<ScheduledLineView spaceId={viewModel.later.spaceId} threadId={viewModel.later.threadId} />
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
