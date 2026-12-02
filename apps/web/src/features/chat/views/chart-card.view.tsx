import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";
import { Visualization, type VisualizationLabels } from "@/shared/ui/visualization";

export interface ChartCardProps extends Omit<ComponentProps<"section">, "title"> {
	readonly title: string | null;
	/** What the chart shows in one line, below it (terminals show only this). */
	readonly summary: string;
	/** The Vega-Lite spec as JSON; drawn with the same rules as a ```vega-lite block (inline data only). */
	readonly spec: string;
	readonly labels: VisualizationLabels;
}

/** The `chart@1` card (ADR-0026, #89): a Vega-Lite chart with its summary. */
export function ChartCardView({
	title,
	summary,
	spec,
	labels,
	className,
	...props
}: ChartCardProps) {
	return (
		<section
			data-card="chart@1"
			className={cx(
				"flex max-w-xl flex-col gap-1 rounded-panel border border-line bg-surface-sunken px-3 py-2 text-sm",
				className,
			)}
			{...props}
		>
			{title && <h4 className="font-medium">{title}</h4>}
			<Visualization kind="vega-lite" source={spec} labels={labels}>
				{null}
			</Visualization>
			<p className="text-ink-muted">{summary}</p>
		</section>
	);
}
