import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import type { AskViewModel } from "../types/ask.types";
import { AskContextView } from "./ask-context.view";
import { AskNoteFieldView } from "./ask-note-field.view";

/**
 * An ask to answer, on its inbox item: what its asker handed over, foldable (#621), and its answers. On a narrow screen
 * the open context is a sheet and the answers are pinned in it, so the person answers after reading.
 */
export function AskView({
	ask,
	heading,
	onAnswer,
	onConfirm,
	onCancel,
	onOpenNote,
	onChangeNote,
	onToggleContext,
}: {
	ask: AskViewModel;
	/** What the sheet is about, e.g. who asks. */
	heading: string;
	onAnswer: (answer: string, confirm: boolean, note?: string) => void;
	onConfirm: () => void;
	onCancel: () => void;
	onOpenNote: () => void;
	onChangeNote: (text: string) => void;
	onToggleContext: () => void;
}) {
	const answers = ask.confirming ? (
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
	) : (
		<div className="flex flex-col gap-2">
			<fieldset
				aria-label={translate("inbox.ask.answers")}
				className="flex flex-wrap items-center gap-2"
			>
				{ask.answers.map((a) => (
					<Button
						key={a.answer}
						variant={a.variant}
						onClick={() => onAnswer(a.answer, a.confirm, ask.note?.text)}
					>
						{a.label}
					</Button>
				))}
				{ask.pending && <p className="text-ink-muted text-sm">{ask.pending}</p>}
				{ask.textHint && <p className="text-ink-muted text-sm">{ask.textHint}</p>}
			</fieldset>
			{ask.note && !ask.note.open && (
				<Button variant="ghost" className="self-start" onClick={onOpenNote}>
					{translate("card.approval.addNote")}
				</Button>
			)}
			{ask.note?.open && (
				<AskNoteFieldView
					text={ask.note.text}
					maxLength={ask.note.maxLength}
					onChange={onChangeNote}
				/>
			)}
		</div>
	);
	const { context } = ask;
	if (!context) {
		return answers;
	}
	return (
		<>
			<AskContextView
				context={context}
				heading={heading}
				answers={answers}
				onToggle={onToggleContext}
			/>
			{!(context.expanded && context.sheet) && answers}
		</>
	);
}
