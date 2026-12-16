import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import {
	AgentStepView,
	AllSetView,
	MachineStepView,
	type TestStepHandlers,
	TestStepView,
} from "@/features/onboarding-proof";
import { cx } from "@/shared/lib/cx";
import { useOnboardingSpecimens } from "../use-cases/use-onboarding-specimens.use-case";

/** What the specimens' controls do: nothing. */
const noHandlers: TestStepHandlers = { onChange: () => undefined, onSend: () => undefined };

/** A specimen with its caption; a step is a list item, so it sits in a list of its own. */
function Frame({
	caption,
	part,
	className,
	children,
}: {
	caption: string;
	part: string;
	className?: string;
	children: ReactNode;
}) {
	return (
		<div data-frame={part} className={cx("flex min-w-0 flex-col gap-1.5", className)}>
			<p className="font-medium text-ink-muted text-xs">{caption}</p>
			<ol className="flex flex-col gap-2">{children}</ol>
		</div>
	);
}

function Part({ part, title, children }: { part: string; title: string; children: ReactNode }) {
	return (
		<section aria-label={title} data-specimen-part={part} className="flex max-w-5xl flex-col gap-4">
			<h3 className="font-semibold text-base">{title}</h3>
			<div className="grid items-start gap-4 lg:grid-cols-2">{children}</div>
		</section>
	);
}

/**
 * The Get started checklist's proof steps (#800), in the workshop: Set up your machine, Your agent is running and Test
 * it in each state, All set, and a phone's width. Drawn from the live views with sample data.
 */
export function OnboardingSpecimensView() {
	const { viewModel } = useOnboardingSpecimens();
	return (
		<section
			id="workshop-onboarding"
			aria-labelledby="ws-onboarding"
			data-specimen="ws-onboarding"
			className="flex flex-col gap-8"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-onboarding" className="font-semibold text-lg">
					{viewModel.title}
				</h2>
				<p className="max-w-5xl text-ink-muted text-sm">{viewModel.description}</p>
			</header>
			<Part part="machine" title={translate("onboarding.specimens.machine")}>
				{viewModel.machines.map((specimen) => (
					<Frame key={specimen.key} caption={specimen.caption} part={specimen.key}>
						<MachineStepView step={specimen.step} />
					</Frame>
				))}
			</Part>
			<Part part="agent" title={translate("onboarding.specimens.agent")}>
				{viewModel.agents.map((specimen) => (
					<Frame key={specimen.key} caption={specimen.caption} part={specimen.key}>
						<AgentStepView step={specimen.step} />
					</Frame>
				))}
			</Part>
			<Part part="test" title={translate("onboarding.specimens.test")}>
				{viewModel.tests.map((specimen) => (
					<Frame key={specimen.key} caption={specimen.caption} part={specimen.key}>
						<TestStepView
							step={specimen.step}
							handlers={noHandlers}
							idPrefix={`specimen-${specimen.key}`}
						/>
					</Frame>
				))}
			</Part>
			<Part part="all-set" title={translate("onboarding.specimens.allSet")}>
				{viewModel.allSet && (
					<div data-frame="all-set" className="flex min-w-0 flex-col gap-1.5">
						<AllSetView allSet={viewModel.allSet} />
					</div>
				)}
				<Frame
					caption={translate("onboarding.specimens.phone")}
					part="phone"
					className="w-[22rem] max-w-full"
				>
					<AgentStepView step={viewModel.phone.agent} />
					<TestStepView
						step={viewModel.phone.test}
						handlers={noHandlers}
						idPrefix="specimen-phone"
					/>
				</Frame>
			</Part>
		</section>
	);
}
