// Message bodies are Markdown (CommonMark + GFM). Rendered with remark/rehype, sanitized with rehype-sanitize's default
// (GitHub) schema and no raw HTML, so a message can't inject markup or scripts (ADR-0018). @mentions become chips;
// ```mermaid and ```vega-lite fences become diagrams and charts (ADR-0026).
import { type ComponentProps, useMemo } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import rehypeSanitize from "rehype-sanitize";
import remarkGfm from "remark-gfm";
import { cx } from "../lib/cx";
import { splitMentions } from "../lib/mentions";
import { visualizationKind } from "../lib/visualizations";
import { Visualization, type VisualizationLabels } from "./visualization";

/** The parts of a hast tree the mention plugin touches. */
interface HastText {
	type: "text";
	value: string;
}
interface HastElement {
	type: "element";
	tagName: string;
	properties: Record<string, unknown>;
	children: HastNode[];
}
type HastNode = HastText | HastElement | { type: string; children?: HastNode[] };

const noMentionsInside = new Set(["a", "code", "pre"]);

/** Turns @handles in text into `<span data-mention>`; runs after sanitizing, so only it creates those spans. */
function rehypeMentions() {
	const visit = (node: HastNode) => {
		if (!("children" in node) || !node.children) {
			return;
		}
		if (node.type === "element" && noMentionsInside.has((node as HastElement).tagName)) {
			return;
		}
		node.children = node.children.flatMap((child): HastNode[] => {
			if (child.type !== "text") {
				visit(child);
				return [child];
			}
			return splitMentions((child as HastText).value).map((segment) =>
				segment.kind === "text"
					? { type: "text", value: segment.text }
					: {
							type: "element",
							tagName: "span",
							properties: { dataMention: segment.handle },
							children: [{ type: "text", value: `@${segment.handle}` }],
						},
			);
		});
	};
	return (tree: HastNode) => visit(tree);
}

/** The text of a hast subtree, such as the code inside a fenced block. */
function textOf(node: HastNode): string {
	if (node.type === "text") {
		return (node as HastText).value;
	}
	return "children" in node && node.children ? node.children.map(textOf).join("") : "";
}

const codeBlockClassName = "overflow-x-auto rounded-control bg-surface-sunken p-3 text-sm";

const components: Components = {
	span: ({ node: _node, ...props }) =>
		"data-mention" in props ? (
			<span
				{...props}
				className="rounded-full bg-accent-soft px-1.5 py-0.5 font-medium text-accent-strong text-sm"
			/>
		) : (
			<span {...props} />
		),
	a: ({ node: _node, ...props }) => (
		<a
			{...props}
			target="_blank"
			rel="noopener noreferrer"
			className="text-accent-strong underline"
		/>
	),
	code: ({ node: _node, className, ...props }) => (
		<code {...props} className={cx("font-mono text-[0.9em]", className)} />
	),
	ul: ({ node: _node, ...props }) => <ul {...props} className="list-disc pl-6" />,
	ol: ({ node: _node, ...props }) => <ol {...props} className="list-decimal pl-6" />,
	blockquote: ({ node: _node, ...props }) => (
		<blockquote {...props} className="border-line border-l-4 pl-3 text-ink-muted" />
	),
};

/** `pre` draws ```mermaid and ```vega-lite fences; every other fence stays a code block. */
function componentsWithVisualizations(labels: VisualizationLabels): Components {
	return {
		...components,
		pre: ({ node, ...props }) => {
			const code = node?.children[0];
			const kind =
				code?.type === "element" && code.tagName === "code"
					? visualizationKind(code.properties.className as string[] | undefined)
					: undefined;
			const block = <pre {...props} className={codeBlockClassName} />;
			if (!kind || !code) {
				return block;
			}
			return (
				<Visualization kind={kind} source={textOf(code as HastNode)} labels={labels}>
					{block}
				</Visualization>
			);
		},
	};
}

export interface MarkdownProps extends Omit<ComponentProps<"div">, "children"> {
	/** Markdown as written in the message. */
	readonly body: string;
	/** Translated notes for diagrams and charts that can't be drawn. */
	readonly labels: VisualizationLabels;
}

/** A message body: sanitized Markdown with mention chips, diagrams and charts. */
export function Markdown({ body, labels, className, ...props }: MarkdownProps) {
	const { diagramFailed, chartFailed, chartRefused } = labels;
	// Stable while the labels are: a new `pre` component would redraw every diagram on each render.
	const withVisualizations = useMemo(
		() => componentsWithVisualizations({ diagramFailed, chartFailed, chartRefused }),
		[diagramFailed, chartFailed, chartRefused],
	);
	return (
		<div className={cx("flex flex-col gap-2 break-words", className)} {...props}>
			<ReactMarkdown
				remarkPlugins={[remarkGfm]}
				rehypePlugins={[rehypeSanitize, rehypeMentions]}
				components={withVisualizations}
			>
				{body}
			</ReactMarkdown>
		</div>
	);
}
