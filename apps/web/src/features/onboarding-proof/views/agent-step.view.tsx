import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import type { AgentStepViewModel } from "../types/proof.types";
import { ProofCommandView } from "./proof-command.view";
import { ProofFactView, ProofStepFrameView } from "./proof-step-frame.view";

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
				<ul aria-label={translate("onboarding.proof.agent.checks")} className="flex flex-col gap-3">
					{step.checks.map((check) => (
						<ProofFactView key={check.key} fact={check}>
							{check.detail && <p className="pl-6 text-ink-muted text-sm">{check.detail}</p>}
							{check.fix && (
								<div className="pl-6">
									<ProofCommandView
										label={translate("onboarding.proof.agent.fix")}
										command={check.fix}
									/>
								</div>
							)}
						</ProofFactView>
					))}
				</ul>
			)}
		</ProofStepFrameView>
	);
}
