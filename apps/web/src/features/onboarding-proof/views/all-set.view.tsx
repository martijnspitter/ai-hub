import type { AllSetViewModel } from "../types/proof.types";

/** All set: what is running, and that the agent answers from the person's own machine. */
export function AllSetView({ allSet }: { allSet: AllSetViewModel }) {
	return (
		<section
			aria-label={allSet.title}
			data-all-set
			className="flex flex-col gap-3 rounded-panel border border-success bg-success-soft p-3"
		>
			<div className="flex flex-col gap-0.5">
				<h2 className="font-semibold text-lg">{allSet.title}</h2>
				<p className="text-ink text-sm">{allSet.summary}</p>
			</div>
			<dl className="flex flex-wrap gap-x-6 gap-y-2 text-sm">
				{allSet.facts.map((fact) => (
					<div key={fact.key} className="flex flex-col">
						<dt className="text-ink-muted text-xs">{fact.label}</dt>
						<dd className="font-medium">{fact.value}</dd>
					</div>
				))}
			</dl>
		</section>
	);
}
