import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { ProofAllSetView, ProofStepsView } from "@/features/onboarding-proof";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CodeBlock } from "@/shared/ui/code-block";
import { CommandLink } from "@/shared/ui/command-link";
import type { StepViewModel } from "../types/onboarding.types";
import { useGetStarted } from "../use-cases/use-get-started.use-case";

function StepView({
	step,
	onRunAction,
}: {
	step: StepViewModel;
	onRunAction: (id: string) => void;
}) {
	return (
		<li
			data-step={step.key}
			data-done={step.done}
			className="flex flex-col gap-2 rounded-panel border border-line bg-surface p-3"
		>
			<div className="flex flex-wrap items-center gap-2">
				<span className={step.done ? "font-medium text-ink-muted line-through" : "font-medium"}>
					{step.label}
				</span>
				<Badge tone={step.done ? "success" : "neutral"}>{step.status}</Badge>
			</div>
			{!step.done && step.hint && <p className="text-ink-muted text-sm">{step.hint}</p>}
			{!step.done &&
				step.commands.map((command) => (
					<div key={command.key} className="flex flex-col gap-1">
						<span className="text-ink-muted text-xs">{command.label}</span>
						<CodeBlock code={command.command} language="sh" labels={markdownLabels()} />
					</div>
				))}
			{!step.done && step.link && (
				<CommandLink
					href={step.link.href}
					className="self-start text-accent-strong text-sm hover:underline"
				>
					{step.link.label}
				</CommandLink>
			)}
			{!step.done && step.action && (
				<Button
					variant="ghost"
					className="self-start"
					onClick={() => step.action && onRunAction(step.action.id)}
				>
					{step.action.label}
				</Button>
			)}
		</li>
	);
}

/** The "Get started" page: what is left before your agent answers you from your own machine. */
export function GetStartedView() {
	const { viewModel, handlers } = useGetStarted();
	return (
		<div className="flex max-w-3xl flex-col gap-5">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{translate("onboarding.title")}</h1>
				<p className="text-ink-muted text-sm">{translate("onboarding.description")}</p>
			</header>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("onboarding.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("onboarding.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "ready" && (
				<>
					{!viewModel.proofOn && (
						<p className="font-medium" role="status">
							{viewModel.allDone ? translate("onboarding.allDone") : viewModel.progress}
						</p>
					)}
					<ol aria-label={translate("onboarding.steps")} className="flex flex-col gap-2">
						{viewModel.required.map((step) => (
							<StepView key={step.key} step={step} onRunAction={handlers.onRunAction} />
						))}
						{viewModel.proofOn && <ProofStepsView />}
					</ol>
					{viewModel.proofOn && <ProofAllSetView />}
					{viewModel.more.length > 0 && (
						<section className="flex flex-col gap-2">
							<h2 className="font-semibold text-lg">{translate("onboarding.more")}</h2>
							<ol aria-label={translate("onboarding.moreSteps")} className="flex flex-col gap-2">
								{viewModel.more.map((step) => (
									<StepView key={step.key} step={step} onRunAction={handlers.onRunAction} />
								))}
							</ol>
						</section>
					)}
					{viewModel.dismissed ? (
						<p className="text-ink-muted text-sm">{translate("onboarding.dismissed")}</p>
					) : (
						<div className="flex items-center gap-3">
							<Button variant="ghost" disabled={!viewModel.canDismiss} onClick={handlers.onDismiss}>
								{translate("onboarding.dismiss")}
							</Button>
							{viewModel.dismissFailed && (
								<p className="text-danger text-sm">{translate("onboarding.dismissFailed")}</p>
							)}
						</div>
					)}
				</>
			)}
		</div>
	);
}
