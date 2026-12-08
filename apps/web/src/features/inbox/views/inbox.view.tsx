import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { AskNoteFieldView } from "@/features/cards";
import { InboxEmptyView } from "@/features/onboarding";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { List, ListRow } from "@/shared/ui/list";
import { Markdown } from "@/shared/ui/markdown";
import type { InboxAskViewModel } from "../types/inbox-item.types";
import { useInbox } from "../use-cases/use-inbox.use-case";

/** What needs you: asks, mentions, direct messages and replies, newest first. */
export function InboxView() {
	const { viewModel, handlers } = useInbox();
	return (
		<div className="flex max-w-3xl flex-col gap-4">
			<h1 className="font-semibold text-2xl">{translate("inbox.title")}</h1>
			{!viewModel.loaded && !viewModel.failed && (
				<p className="text-ink-muted">{translate("inbox.loading")}</p>
			)}
			{viewModel.failed && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("inbox.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.isEmpty && <InboxEmptyView />}
			{viewModel.items.length > 0 && (
				<List aria-label={translate("inbox.title")}>
					{viewModel.items.map((item) => (
						<ListRow
							key={item.id}
							selected={item.id === viewModel.selectedId}
							onSelect={() => handlers.onSelect(item.id)}
							className="px-3 py-3"
						>
							<div className="flex flex-col gap-2">
								<header className="flex flex-wrap items-baseline gap-x-2 text-sm">
									<span className="font-medium">{item.why}</span>
									<span>{item.author}</span>
									<span className="text-ink-muted">{item.where}</span>
									<time className="text-ink-muted text-xs">{item.time}</time>
								</header>
								<Markdown body={item.body} labels={markdownLabels()} />
								{item.ask && (
									<AskAnswers
										itemId={item.id}
										ask={item.ask}
										onAnswer={handlers.onAnswer}
										onConfirm={handlers.onConfirmAnswer}
										onCancel={handlers.onCancelAnswer}
										onOpenNote={handlers.onOpenNote}
										onChangeNote={handlers.onChangeNote}
									/>
								)}
								<footer className="flex gap-2">
									<Button asChild variant="primary">
										<CommandLink href={item.path}>{translate("inbox.open")}</CommandLink>
									</Button>
									<Button onClick={() => handlers.onDone(item.id)}>
										{translate("inbox.done")}
									</Button>
								</footer>
							</div>
						</ListRow>
					))}
				</List>
			)}
		</div>
	);
}

function AskAnswers({
	itemId,
	ask,
	onAnswer,
	onConfirm,
	onCancel,
	onOpenNote,
	onChangeNote,
}: {
	itemId: string;
	ask: InboxAskViewModel;
	onAnswer: (
		itemId: string,
		askId: string,
		answer: string,
		confirm: boolean,
		note?: string,
	) => void;
	onConfirm: () => void;
	onCancel: () => void;
	onOpenNote: (askId: string) => void;
	onChangeNote: (askId: string, text: string) => void;
}) {
	if (ask.confirming) {
		return (
			<div
				role="alertdialog"
				aria-label={ask.confirming}
				className="flex flex-wrap items-center gap-2"
			>
				<p className="font-medium">{ask.confirming}</p>
				<Button variant="primary" onClick={onConfirm}>
					{translate("card.approval.confirmYes")}
				</Button>
				<Button onClick={onCancel}>{translate("card.approval.confirmNo")}</Button>
			</div>
		);
	}
	return (
		<div className="flex flex-col gap-2">
			<fieldset
				aria-label={translate("inbox.ask.answers")}
				className="flex flex-wrap items-center gap-2"
			>
				{ask.answers.map((a) => (
					<Button
						key={a.answer}
						variant={a.variant}
						onClick={() => onAnswer(itemId, ask.id, a.answer, a.confirm, ask.note?.text)}
					>
						{a.label}
					</Button>
				))}
				{ask.pending && <p className="text-ink-muted text-sm">{ask.pending}</p>}
				{ask.textHint && <p className="text-ink-muted text-sm">{ask.textHint}</p>}
			</fieldset>
			{ask.note && !ask.note.open && (
				<Button variant="ghost" className="self-start" onClick={() => onOpenNote(ask.id)}>
					{translate("card.approval.addNote")}
				</Button>
			)}
			{ask.note?.open && (
				<AskNoteFieldView
					text={ask.note.text}
					maxLength={ask.note.maxLength}
					onChange={(text) => onChangeNote(ask.id, text)}
				/>
			)}
		</div>
	);
}
