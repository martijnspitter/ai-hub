import { translate } from "@/core/i18n/translate";
import { AddressedChipsView } from "@/features/addressed";
import { ScheduledLineView, ScheduleLaterView } from "@/features/scheduled-messages";
import { Button } from "@/shared/ui/button";
import { SplitButton } from "@/shared/ui/split-button";
import { SuggestionsList } from "@/shared/ui/suggestions-list";
import { type ComposerProps, useComposer } from "../use-cases/use-composer.use-case";
import { ComposerInputView } from "./composer-input.view";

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
			<ComposerInputView viewModel={viewModel} handlers={handlers} />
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
			{viewModel.tooLong && (
				<p
					id={viewModel.tooLongId}
					className="flex basis-full flex-wrap gap-x-2 text-danger text-xs"
				>
					<span role="alert">{viewModel.tooLong.line}</span>
					<span className="tabular-nums">{viewModel.tooLong.over}</span>
				</p>
			)}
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
