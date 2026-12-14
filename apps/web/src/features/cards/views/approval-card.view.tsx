import type { ComponentProps } from "react";
import { AskContextView, type AskContextViewModel, AskNoteFieldView } from "@/features/asks";
import { cx } from "@/shared/lib/cx";
import { Badge, type BadgeTone } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Markdown, type MarkdownLabels } from "@/shared/ui/markdown";

interface ApprovalCardOption {
	readonly answer: string;
	readonly label: string;
	readonly variant: "primary" | "secondary";
	/** It can't be undone: pressing it asks for a confirmation first. */
	readonly confirm: boolean;
}

interface ApprovalCardLabels {
	/** The group of answer buttons, e.g. "Answer". */
	readonly answers: string;
	/** Marks an answer that can't be undone, e.g. "can't be undone". */
	readonly cantUndo: string;
	readonly confirmYes: string;
	readonly confirmNo: string;
	/** The button that opens the note field, e.g. "Add a note". */
	readonly addNote: string;
	/** Names the note an answer came with, e.g. "Note with the answer". */
	readonly answerNote: string;
	readonly markdown: MarkdownLabels;
}

export interface ApprovalCardProps extends Omit<ComponentProps<"section">, "title"> {
	/** The ask's state in words, e.g. "Waiting for an answer", and its tone. */
	readonly state: string;
	readonly tone: BadgeTone;
	/** Who asks whom, e.g. "Anna's agent asks Anna". */
	readonly asked: string;
	/** What happens when it is approved, or null. */
	readonly consequence: string | null;
	/** The answer buttons; empty when you can't answer (any more). */
	readonly options: readonly ApprovalCardOption[];
	/** Who it waits for, or who answered what and when. */
	readonly status: string;
	/** An answer waiting for confirmation, as a question; null when none is. */
	readonly confirming: string | null;
	/** The note field of an ask that takes one (#406); null when it takes none. */
	readonly note: {
		readonly open: boolean;
		readonly text: string;
		readonly maxLength: number;
	} | null;
	/** What the asker handed over (#621); null when it handed over nothing. */
	readonly askContext: AskContextViewModel | null;
	/** The note the answer came with (#734), Markdown; null without one. */
	readonly answerNote: string | null;
	readonly labels: ApprovalCardLabels;
	readonly onToggleContext: () => void;
	readonly onAnswer: (answer: string, confirm: boolean) => void;
	readonly onConfirm: () => void;
	readonly onCancel: () => void;
	readonly onOpenNote: () => void;
	readonly onChangeNote: (text: string) => void;
}

/**
 * The `approval@1` card (ADR-0026, #90): an ask with buttons. The hub updates it in place once it is answered or
 * expires. A button only calls back; what it does (answer_ask) and who may is decided elsewhere.
 */
export function ApprovalCardView({
	state,
	tone,
	asked,
	consequence,
	options,
	status,
	confirming,
	note,
	askContext,
	answerNote,
	labels,
	onToggleContext,
	onAnswer,
	onConfirm,
	onCancel,
	onOpenNote,
	onChangeNote,
	className,
	...props
}: ApprovalCardProps) {
	// With the context open as a sheet the answers are pinned in it, not in the card behind.
	const inSheet = askContext?.expanded === true && askContext.sheet;
	const answerBlock = (
		<>
			{confirming ? (
				<div
					role="alertdialog"
					aria-label={confirming}
					className="flex flex-wrap items-center gap-2"
				>
					<p className="font-medium">{confirming}</p>
					<Button variant="primary" onClick={onConfirm}>
						{labels.confirmYes}
					</Button>
					<Button onClick={onCancel}>{labels.confirmNo}</Button>
				</div>
			) : (
				options.length > 0 && (
					<fieldset aria-label={labels.answers} className="flex flex-wrap items-center gap-2">
						{options.map((option) => (
							<Button
								key={option.answer}
								variant={option.variant}
								onClick={() => onAnswer(option.answer, option.confirm)}
								title={option.confirm ? labels.cantUndo : undefined}
							>
								{option.label}
							</Button>
						))}
					</fieldset>
				)
			)}
			{note && !confirming && options.length > 0 && !note.open && (
				<Button variant="ghost" className="self-start" onClick={onOpenNote}>
					{labels.addNote}
				</Button>
			)}
			{note?.open && !confirming && (
				<AskNoteFieldView text={note.text} maxLength={note.maxLength} onChange={onChangeNote} />
			)}
		</>
	);
	return (
		<section
			data-card="approval@1"
			className={cx(
				"flex flex-col gap-1.5 rounded-panel border border-line bg-surface-sunken px-3 py-2 text-sm",
				className,
			)}
			{...props}
		>
			<header className="flex flex-wrap items-center gap-2">
				<Badge tone={tone}>{state}</Badge>
				<span className="font-medium">{asked}</span>
			</header>
			{consequence && <p className="break-words">{consequence}</p>}
			{askContext && (
				<AskContextView
					context={askContext}
					heading={asked}
					answers={answerBlock}
					onToggle={onToggleContext}
				/>
			)}
			{!inSheet && answerBlock}
			<p className="text-ink-muted text-xs">{status}</p>
			{answerNote && (
				<blockquote
					aria-label={labels.answerNote}
					className="line-clamp-4 border-line border-l-2 pl-3"
				>
					<Markdown body={answerNote} labels={labels.markdown} />
				</blockquote>
			)}
		</section>
	);
}
