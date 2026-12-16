import type { ReactNode } from "react";
import { cx } from "@/shared/lib/cx";
import { Badge, type BadgeTone } from "@/shared/ui/badge";
import { Icon } from "@/shared/ui/icon";
import type {
	ProofFactViewModel,
	ProofStepFrameViewModel,
	ProofStepState,
} from "../types/proof.types";

const tones: Readonly<Record<ProofStepState, BadgeTone>> = {
	done: "success",
	todo: "neutral",
	problem: "danger",
};

/** One proof step of the checklist: its name and badge, its hint until it is done, then what the step shows. */
export function ProofStepFrameView({
	step,
	children,
}: {
	step: ProofStepFrameViewModel;
	children: ReactNode;
}) {
	return (
		<li
			data-step={step.key}
			data-state={step.state}
			className="flex flex-col gap-3 rounded-panel border border-line bg-surface p-3"
		>
			<div className="flex flex-wrap items-center gap-2">
				<span
					className={
						step.state === "done" ? "font-medium text-ink-muted line-through" : "font-medium"
					}
				>
					{step.label}
				</span>
				<Badge tone={tones[step.state]}>{step.status}</Badge>
			</div>
			{step.state !== "done" && <p className="text-ink-muted text-sm">{step.hint}</p>}
			{children}
		</li>
	);
}

/** A ✓ or ✗ with its words; the status is also said to screen readers. */
export function ProofFactView({
	fact,
	children,
}: {
	fact: ProofFactViewModel;
	children?: ReactNode;
}) {
	return (
		<li data-fact={fact.key} data-ok={fact.ok} className="flex flex-col gap-1.5">
			<div className="flex items-start gap-2 text-sm">
				<Icon
					name={fact.ok ? "check" : "close"}
					className={cx("mt-0.5", fact.ok ? "text-success" : "text-danger")}
				/>
				<span className={fact.ok ? "text-ink" : "font-medium text-ink"}>
					<span aria-hidden="true">{fact.label}</span>
					<span className="sr-only">{fact.srLabel}</span>
				</span>
			</div>
			{children}
		</li>
	);
}
