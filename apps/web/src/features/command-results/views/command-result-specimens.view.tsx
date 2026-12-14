import type { ResultVariant } from "../types/command-result.types";
import { useCommandResultSpecimens } from "../use-cases/use-command-result-specimens.use-case";
import { ResultFrameView } from "./result-frame.view";
import { ResultLayoutView, WaitingSectionsView } from "./result-layouts.view";

function Variant({ variant }: { variant: ResultVariant }) {
	return (
		<div data-variant={variant.key} className="flex min-w-0 flex-col gap-2">
			<div className="flex flex-col gap-0.5">
				<h4 className="font-semibold text-ink text-sm">{variant.name}</h4>
				<p className="text-ink-muted text-xs">{variant.description}</p>
			</div>
			<ResultFrameView frame={variant.result.frame}>
				<ResultLayoutView layout={variant.layout} />
			</ResultFrameView>
		</div>
	);
}

/**
 * The command result card (#752, ADR-0038 amendment 2) in the workshop: the frame in each state, then `/standup` and
 * `/review` in two layouts each, for the owner to pick one per command.
 */
export function CommandResultSpecimensView() {
	const { viewModel } = useCommandResultSpecimens();
	const { frames, standup, review } = viewModel;
	return (
		<section
			id="workshop-command-results"
			aria-labelledby="ws-command-result"
			data-specimen="ws-command-result"
			className="flex flex-col gap-6"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-command-result" className="font-semibold text-lg">
					{viewModel.title}
				</h2>
				<p className="text-ink-muted text-sm">{viewModel.description}</p>
			</header>
			<section
				aria-label={frames.title}
				data-specimen-part="frames"
				className="flex flex-col gap-3"
			>
				<h3 className="font-semibold text-base">{frames.title}</h3>
				<div className="grid max-w-5xl gap-4 lg:grid-cols-2">
					{frames.results.map((result) => (
						<ResultFrameView key={result.key} frame={result.frame}>
							{result.sections.length > 0 && <WaitingSectionsView sections={result.sections} />}
						</ResultFrameView>
					))}
				</div>
			</section>
			{[standup, review].map((group) => (
				<section
					key={group.title}
					aria-label={group.title}
					data-specimen-part={group === standup ? "standup" : "review"}
					className="flex flex-col gap-3"
				>
					<h3 className="font-semibold text-base">{group.title}</h3>
					<div className="flex max-w-5xl flex-col gap-6">
						{group.variants.map((variant) => (
							<Variant key={variant.key} variant={variant} />
						))}
					</div>
				</section>
			))}
		</section>
	);
}
