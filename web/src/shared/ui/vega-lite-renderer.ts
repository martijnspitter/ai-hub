// Loaded lazily (dynamic import from visualization.tsx), so Vega and Vega-Lite stay out of the main bundle.
import embed, { type VisualizationSpec } from "vega-embed";
import { expressionInterpreter } from "vega-interpreter";
import { type VisualizationTheme, vegaLiteEmbedOptions } from "../lib/visualizations";

/**
 * Draws a checked ```vega-lite spec (see checkVegaLiteSpec) into `container`; throws if Vega-Lite can't compile it.
 * Returns the function that releases the chart.
 */
export async function renderVegaLite(
	container: HTMLElement,
	spec: Record<string, unknown>,
	theme: VisualizationTheme,
): Promise<() => void> {
	const result = await embed(container, spec as VisualizationSpec, {
		...vegaLiteEmbedOptions(theme),
		expr: expressionInterpreter,
	});
	return result.finalize;
}
