import { translate } from "@/core/i18n/translate";
import type { MachineStepViewModel } from "../types/proof.types";
import { ProofCommandView } from "./proof-command.view";
import { ProofFactView, ProofStepFrameView } from "./proof-step-frame.view";

/** Set up your machine: the one command, and the two facts that tick it (the CLI signed in, a runner registered). */
export function MachineStepView({ step }: { step: MachineStepViewModel }) {
	return (
		<ProofStepFrameView step={step}>
			{step.command && (
				<ProofCommandView
					label={translate("onboarding.proof.machine.command")}
					command={step.command}
				/>
			)}
			{step.fromSource && (
				<div className="flex flex-col gap-1">
					<p className="text-ink-muted text-sm">
						{translate("onboarding.proof.machine.fromSource")}
					</p>
					<ProofCommandView
						label={translate("onboarding.proof.machine.fromSourceCommand")}
						command="make install"
					/>
				</div>
			)}
			<ul
				aria-label={translate("onboarding.proof.machine.facts")}
				className="flex flex-col gap-1.5"
			>
				{step.facts.map((fact) => (
					<ProofFactView key={fact.key} fact={fact} />
				))}
			</ul>
		</ProofStepFrameView>
	);
}
