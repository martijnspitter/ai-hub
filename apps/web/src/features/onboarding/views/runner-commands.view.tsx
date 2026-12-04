import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { CodeBlock } from "@/shared/ui/code-block";
import { useOnboardingHint } from "../use-cases/use-onboarding-hint.use-case";

/** What to run to connect a machine (a runner), as the hub says it, each command copyable. */
export function RunnerCommandsView() {
	const { viewModel } = useOnboardingHint();
	return (
		<div className="flex flex-col gap-2">
			<p className="text-ink-muted">{translate("agent.runners.empty")}</p>
			{viewModel.runnerCommands.map((command) => (
				<div key={command.key} className="flex flex-col gap-1">
					<span className="text-ink-muted text-xs">{command.label}</span>
					<CodeBlock code={command.command} language="sh" labels={markdownLabels()} />
				</div>
			))}
		</div>
	);
}
