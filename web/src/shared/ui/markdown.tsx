// Message bodies are Markdown (CommonMark + GFM). Rendered with remark/rehype, sanitized with rehype-sanitize's default
// (GitHub) schema and no raw HTML, so a message can't inject markup or scripts (ADR-0018). @mentions become chips.
import type { ComponentProps } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import rehypeSanitize from "rehype-sanitize";
import remarkGfm from "remark-gfm";
import { cx } from "../lib/cx";
import { splitMentions } from "../lib/mentions";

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
	pre: ({ node: _node, ...props }) => (
		<pre {...props} className="overflow-x-auto rounded-control bg-surface-sunken p-3 text-sm" />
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

export interface MarkdownProps extends Omit<ComponentProps<"div">, "children"> {
	/** Markdown as written in the message. */
	readonly body: string;
}

/** A message body: sanitized Markdown with mention chips. */
export function Markdown({ body, className, ...props }: MarkdownProps) {
	return (
		<div className={cx("flex flex-col gap-2 break-words", className)} {...props}>
			<ReactMarkdown
				remarkPlugins={[remarkGfm]}
				rehypePlugins={[rehypeSanitize, rehypeMentions]}
				components={components}
			>
				{body}
			</ReactMarkdown>
		</div>
	);
}
