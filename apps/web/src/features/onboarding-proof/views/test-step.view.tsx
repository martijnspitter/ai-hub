import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { fieldClass } from "@/shared/ui/field-styles";
import { Icon, type IconName } from "@/shared/ui/icon";
import { Textarea } from "@/shared/ui/textarea";
import type {
	TestStageState,
	TestStageViewModel,
	TestStallViewModel,
	TestStepViewModel,
} from "../types/proof.types";
import { ProofCommandView } from "./proof-command.view";
import { ProofStepFrameView } from "./proof-step-frame.view";

export interface TestStepHandlers {
	readonly onChange: (body: string) => void;
	readonly onSend: () => void;
}

const stageIcons: Readonly<Record<TestStageState, IconName>> = {
	done: "check",
	current: "running",
	stalled: "blocked",
	pending: "waiting",
};

const stageTones: Readonly<Record<TestStageState, string>> = {
	done: "text-success",
	current: "text-accent-strong",
	stalled: "text-danger",
	pending: "text-ink-muted",
};

function StageView({ stage }: { stage: TestStageViewModel }) {
	return (
		<li
			data-stage={stage.key}
			data-state={stage.state}
			aria-current={stage.state === "current" || stage.state === "stalled" ? "step" : undefined}
			className="flex items-center gap-2 text-sm"
		>
			<Icon
				name={stageIcons[stage.state]}
				className={cx(
					stageTones[stage.state],
					stage.state === "current" && "motion-safe:animate-spin",
				)}
			/>
			<span className={stage.state === "pending" ? "text-ink-muted" : "text-ink"}>
				<span aria-hidden="true">{stage.label}</span>
				<span className="sr-only">{stage.srLabel}</span>
			</span>
		</li>
	);
}

/** Why the stage is stuck, and what to do about it. */
function StallView({ stall }: { stall: TestStallViewModel }) {
	return (
		<div
			role="alert"
			data-stall={stall.reason}
			className="flex flex-col gap-2 rounded-control border border-danger bg-danger-soft p-3"
		>
			<p className="font-medium text-danger text-sm">{stall.title}</p>
			<p className="break-words text-ink text-sm">{stall.body}</p>
			{stall.command && (
				<ProofCommandView label={translate("onboarding.proof.stall.run")} command={stall.command} />
			)}
			{stall.link && (
				<CommandLink
					href={stall.link.href}
					className="min-h-11 self-start text-accent-strong text-sm hover:underline"
				>
					{stall.link.label}
				</CommandLink>
			)}
		</div>
	);
}

/**
 * Test it: a first message to your agent, prefilled and editable, then its stages as they happen. A stage that stalls
 * says why and what to do.
 */
export function TestStepView({
	step,
	handlers,
	idPrefix = "test-message",
}: {
	step: TestStepViewModel;
	handlers: TestStepHandlers;
	idPrefix?: string;
}) {
	const fieldId = `${idPrefix}-body`;
	return (
		<ProofStepFrameView step={step}>
			{step.phase === "compose" && (
				<form
					className="flex flex-col gap-2"
					onSubmit={(event) => {
						event.preventDefault();
						handlers.onSend();
					}}
				>
					<label htmlFor={fieldId} className="text-ink-muted text-xs">
						{translate("onboarding.proof.test.field")}
					</label>
					<Textarea
						id={fieldId}
						rows={3}
						className={cx(fieldClass, "min-h-24 resize-y")}
						value={step.draft}
						onChange={(event) => handlers.onChange(event.target.value)}
					/>
					<div className="flex flex-wrap items-center gap-3">
						<Button type="submit" variant="primary" className="min-h-11" disabled={!step.canSend}>
							{translate("onboarding.proof.test.send")}
						</Button>
						{step.sendFailed && (
							<p role="alert" className="text-danger text-sm">
								{translate("onboarding.proof.test.sendFailed")}
							</p>
						)}
					</div>
				</form>
			)}
			{step.stages.length > 0 && (
				<ol aria-label={translate("onboarding.proof.test.stages")} className="flex flex-col gap-2">
					{step.stages.map((stage) => (
						<StageView key={stage.key} stage={stage} />
					))}
				</ol>
			)}
			{step.stall && <StallView stall={step.stall} />}
		</ProofStepFrameView>
	);
}
