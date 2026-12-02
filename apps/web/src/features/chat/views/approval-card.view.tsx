import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";
import { Badge, type BadgeTone } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";

export interface ApprovalCardOption {
	readonly answer: string;
	readonly label: string;
	readonly variant: "primary" | "secondary";
	/** It can't be undone: pressing it asks for a confirmation first. */
	readonly confirm: boolean;
}

export interface ApprovalCardLabels {
	/** The group of answer buttons, e.g. "Answer". */
	readonly answers: string;
	/** Marks an answer that can't be undone, e.g. "can't be undone". */
	readonly cantUndo: string;
	readonly confirmYes: string;
	readonly confirmNo: string;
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
	readonly labels: ApprovalCardLabels;
	readonly onAnswer: (answer: string, confirm: boolean) => void;
	readonly onConfirm: () => void;
	readonly onCancel: () => void;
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
	labels,
	onAnswer,
	onConfirm,
	onCancel,
	className,
	...props
}: ApprovalCardProps) {
	return (
		<section
			data-card="approval@1"
			className={cx(
				"flex max-w-xl flex-col gap-1.5 rounded-panel border border-line bg-surface-sunken px-3 py-2 text-sm",
				className,
			)}
			{...props}
		>
			<header className="flex flex-wrap items-center gap-2">
				<Badge tone={tone}>{state}</Badge>
				<span className="font-medium">{asked}</span>
			</header>
			{consequence && <p className="break-words">{consequence}</p>}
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
			<p className="text-ink-muted text-xs">{status}</p>
		</section>
	);
}
