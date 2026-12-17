import { MachineChecksView } from "@/features/machines";
import { Badge } from "@/shared/ui/badge";
import type { AgentStepViewModel } from "../types/proof.types";
import { ProofStepFrameView } from "./proof-step-frame.view";

/**
 * Your agent is running: live presence, and the daemon's setup checks, each ✗ with the command that fixes it. It is
 * a ✓ only while online with every check passing, and shows again when that breaks.
 */
export function AgentStepView({ step }: { step: AgentStepViewModel }) {
	return (
		<ProofStepFrameView step={step}>
			<div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm" data-presence>
				<Badge tone={step.presenceTone}>{step.presence}</Badge>
				{step.lastSeen && <span className="text-ink-muted">{step.lastSeen}</span>}
				{step.where && <span className="text-ink-muted">{step.where}</span>}
			</div>
			{step.state !== "done" && step.checks.length > 0 && (
				<MachineChecksView checks={step.checks} />
			)}
		</ProofStepFrameView>
	);
}
