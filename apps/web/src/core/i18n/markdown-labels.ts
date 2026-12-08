import type { MarkdownLabels } from "@/shared/ui/markdown";
import { translate } from "./translate";

let labels: MarkdownLabels | undefined;

/**
 * The translated copy `<Markdown>` shows (shared never translates): notes for diagrams and charts it can't draw, and
 * the code blocks' header and fold. The same object every time, so a body's blocks aren't redrawn on each render.
 */
export function markdownLabels(): MarkdownLabels {
	labels ??= {
		diagramFailed: (reason) => translate("markdown.diagramFailed", { reason }),
		chartFailed: translate("markdown.chartFailed"),
		chartRefused: translate("markdown.chartRefused"),
		expand: (kind) =>
			translate(
				kind === "mermaid" ? "visualization.expand.mermaid" : "visualization.expand.vegaLite",
			),
		commentOn: (label) => `${label} (${translate("markdown.reference.comment")})`,
		copyCode: translate("markdown.code.copy"),
		codeCopied: translate("markdown.code.copied"),
		plainText: translate("markdown.code.plainText"),
		showMoreLines: (count) =>
			count === 1
				? translate("markdown.code.showMore.one")
				: translate("markdown.code.showMore.other", { count }),
	};
	return labels;
}
