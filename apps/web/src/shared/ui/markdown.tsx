// Message bodies are Markdown (CommonMark + GFM). Rendered with remark/rehype, sanitized with rehype-sanitize's default
// (GitHub) schema and no raw HTML, so a message can't inject markup or scripts (ADR-0018). @mentions become chips;
// ```mermaid and ```vega-lite fences become diagrams and charts (ADR-0026); other fences become code blocks (#161).
import { type ComponentProps, useMemo } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import rehypeSanitize from "rehype-sanitize";
import remarkGfm from "remark-gfm";
import { fenceLanguage } from "../lib/code-languages";
import { cx } from "../lib/cx";
import { splitMentions } from "../lib/mentions";
import { visualizationKind } from "../lib/visualizations";
import { CodeBlock, type CodeBlockLabels } from "./code-block";
import { Visualization, type VisualizationLabels } from "./visualization";

/** Translated copy for what a body draws: diagrams and charts, and code blocks. */
export interface MarkdownLabels extends VisualizationLabels, CodeBlockLabels {}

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

/** Running text stops at a readable line length (#159); code, tables, cards and diagrams use the full width. */
const reading = "max-w-reading";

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
	// Inline code only: fenced blocks are drawn whole by `pre` below.
	code: ({ node: _node, className, ...props }) => (
		<code
			{...props}
			className={cx("rounded bg-surface-sunken px-1 py-0.5 font-mono text-[0.9em]", className)}
		/>
	),
	p: ({ node: _node, ...props }) => <p {...props} className={reading} />,
	h1: ({ node: _node, ...props }) => (
		<h1 {...props} className={cx(reading, "font-semibold text-xl")} />
	),
	h2: ({ node: _node, ...props }) => (
		<h2 {...props} className={cx(reading, "font-semibold text-lg")} />
	),
	h3: ({ node: _node, ...props }) => <h3 {...props} className={cx(reading, "font-semibold")} />,
	h4: ({ node: _node, ...props }) => <h4 {...props} className={cx(reading, "font-semibold")} />,
	h5: ({ node: _node, ...props }) => <h5 {...props} className={cx(reading, "font-semibold")} />,
	h6: ({ node: _node, ...props }) => <h6 {...props} className={cx(reading, "font-semibold")} />,
	ul: ({ node: _node, ...props }) => <ul {...props} className={cx(reading, "list-disc pl-6")} />,
	ol: ({ node: _node, ...props }) => <ol {...props} className={cx(reading, "list-decimal pl-6")} />,
	blockquote: ({ node: _node, ...props }) => (
		<blockquote {...props} className={cx(reading, "border-line border-l-4 pl-3 text-ink-muted")} />
	),
	// Tables break out to the full width and scroll sideways instead of squeezing their columns.
	table: ({ node: _node, ...props }) => (
		<div className="overflow-x-auto">
			<table {...props} className="border-collapse text-sm" />
		</div>
	),
	th: ({ node: _node, ...props }) => (
		<th {...props} className="border-line border-b px-3 py-1.5 text-left font-semibold" />
	),
	td: ({ node: _node, ...props }) => (
		<td {...props} className="border-line border-b px-3 py-1.5 align-top" />
	),
};

/** `pre` draws ```mermaid and ```vega-lite fences; every other fence is a code block (with the same code as fallback). */
function componentsWithBlocks(labels: MarkdownLabels): Components {
	return {
		...components,
		pre: ({ node }) => {
			const code = node?.children[0];
			const className =
				code?.type === "element" && code.tagName === "code"
					? (code.properties.className as string[] | undefined)
					: undefined;
			const kind = visualizationKind(className);
			// The fence's final newline isn't part of the code.
			const source = code ? textOf(code as HastNode).replace(/\n$/, "") : "";
			const block = <CodeBlock code={source} language={fenceLanguage(className)} labels={labels} />;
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
	/** Translated notes for diagrams and charts that can't be drawn, and the code blocks' copy. */
	readonly labels: MarkdownLabels;
}

/** A message body: sanitized Markdown with mention chips, diagrams and charts. */
export function Markdown({ body, labels, className, ...props }: MarkdownProps) {
	// Stable while the labels are (markdownLabels() gives the same object every time): a new `pre` component would
	// redraw every diagram and code block on each render.
	const withBlocks = useMemo(() => componentsWithBlocks(labels), [labels]);
	return (
		<div className={cx("flex flex-col gap-2 break-words", className)} {...props}>
			<ReactMarkdown
				remarkPlugins={[remarkGfm]}
				rehypePlugins={[rehypeSanitize, rehypeMentions]}
				components={withBlocks}
			>
				{body}
			</ReactMarkdown>
		</div>
	);
}
