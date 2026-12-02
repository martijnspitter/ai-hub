// Loaded lazily (dynamic import from visualization.tsx), so Mermaid stays out of the main bundle.
import mermaid from "mermaid";
import { mermaidConfig, type VisualizationTheme } from "../lib/visualizations";

/** Draws a ```mermaid block into `container`; throws if the diagram is invalid. */
export async function renderMermaid(
	container: HTMLElement,
	id: string,
	source: string,
	theme: VisualizationTheme,
): Promise<void> {
	mermaid.initialize(mermaidConfig(theme));
	const { svg } = await mermaid.render(id, source);
	// The SVG comes from Mermaid in strict mode without HTML labels: labels are sanitized and no handlers are bound.
	container.innerHTML = svg;
}
