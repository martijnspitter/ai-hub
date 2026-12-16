import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { useProofSteps } from "../use-cases/use-proof-steps.use-case";
import { AgentStepView } from "./agent-step.view";
import { MachineStepView } from "./machine-step.view";
import { TestStepView } from "./test-step.view";

/**
 * The three proof steps (#800) as list items of the Get started checklist: Set up your machine, Your agent is running
 * and Test it. Render it inside the checklist's `<ol>`.
 */
export function ProofStepsView() {
	const { viewModel, handlers } = useProofSteps();
	if (viewModel.steps) {
		return (
			<>
				<MachineStepView step={viewModel.steps.machine} />
				<AgentStepView step={viewModel.steps.agent} />
				<TestStepView
					step={viewModel.steps.test}
					handlers={{ onChange: handlers.onChangeTestMessage, onSend: handlers.onSendTest }}
				/>
			</>
		);
	}
	return (
		<li className="flex items-center gap-3 rounded-panel border border-line bg-surface p-3">
			{viewModel.status === "failed" ? (
				<>
					<p className="text-danger">{translate("onboarding.proof.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</>
			) : (
				<p className="text-ink-muted">{translate("onboarding.proof.loading")}</p>
			)}
		</li>
	);
}
