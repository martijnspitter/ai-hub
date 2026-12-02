import type { VisualizationLabels } from "@/shared/ui/visualization";
import { translate } from "./translate";

/** The translated notes `<Markdown>` shows for diagrams and charts it can't draw (shared never translates). */
export function markdownLabels(): VisualizationLabels {
	return {
		diagramFailed: translate("markdown.diagramFailed"),
		chartFailed: translate("markdown.chartFailed"),
		chartRefused: translate("markdown.chartRefused"),
	};
}
