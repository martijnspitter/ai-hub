import type { ReactNode } from "react";
import { Badge, type BadgeTone } from "@/shared/ui/badge";
import type { ProofStepFrameViewModel, ProofStepState } from "../types/proof.types";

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
