import { translate } from "@/core/i18n/translate";
import { Tabs } from "@/shared/ui/tabs";
import type { ResultLayout, ResultSection } from "../types/command-result.types";
import { ResultElementView } from "./result-elements.view";

function SectionHeading({ section, level = 3 }: { section: ResultSection; level?: 3 | 4 }) {
	const Heading = level === 3 ? "h3" : "h4";
	return (
		<Heading className="flex items-center gap-1.5 font-semibold text-ink-muted text-xs uppercase tracking-wide">
			{section.title}
			{section.count && (
				<span className="rounded-full bg-surface-sunken px-1.5 font-medium text-[0.6875rem] text-ink-muted">
					{section.count}
				</span>
			)}
		</Heading>
	);
}

function SectionBody({ section }: { section: ResultSection }) {
	if (section.elements.length === 0) {
		return <p className="text-ink-muted text-sm italic">{section.empty}</p>;
	}
	return (
		<div className="flex flex-col gap-3">
			{section.elements.map((element) => (
				<ResultElementView key={element.key} element={element} />
			))}
		</div>
	);
}

/** The declared sections with nothing in them yet: their titles, and a line that the agent is still at work. */
export function WaitingSectionsView({ sections }: { sections: readonly ResultSection[] }) {
	return (
		<ul aria-label={translate("commandResult.sections")} className="flex flex-col gap-1.5">
			{sections.map((section) => (
				<li
					key={section.id}
					className="flex items-center justify-between gap-3 rounded-control bg-surface-sunken px-3 py-2"
				>
					<span className="font-medium text-ink-muted text-sm">{section.title}</span>
					<span className="h-2 w-24 animate-pulse rounded-full bg-line" aria-hidden="true" />
				</li>
			))}
		</ul>
	);
}

/** A result's sections in the layout its command declares: columns or tabs. */
export function ResultLayoutView({ layout }: { layout: ResultLayout }) {
	switch (layout.kind) {
		case "columns":
			return (
				<div className="grid gap-4 md:grid-cols-3">
					{layout.sections.map((section) => (
						<section
							key={section.id}
							aria-label={section.title}
							className="flex flex-col gap-2 rounded-control border border-line-soft p-3"
						>
							<SectionHeading section={section} />
							<SectionBody section={section} />
						</section>
					))}
				</div>
			);
		case "tabs":
			return (
				<Tabs
					aria-label={translate("commandResult.sections")}
					defaultValue={layout.defaultTab}
					tabs={layout.sections.map((section, index) => ({
						value: section.id,
						label: layout.tabs[index]?.label ?? section.title,
						content:
							section.id === "diagrams" ? (
								<div className="grid gap-4 lg:grid-cols-2">
									{section.elements.map((element) => (
										<ResultElementView key={element.key} element={element} />
									))}
								</div>
							) : (
								<SectionBody section={section} />
							),
					}))}
				/>
			);
	}
}
