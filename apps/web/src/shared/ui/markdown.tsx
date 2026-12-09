// Message bodies are Markdown (CommonMark + GFM). Rendered with remark/rehype, sanitized with rehype-sanitize's default
// (GitHub) schema and no raw HTML, so a message can't inject markup or scripts (ADR-0018). @mentions become chips;
// ```mermaid and ```vega-lite fences become diagrams and charts (ADR-0026); other fences become code blocks (#161).
import { type ComponentProps, useMemo } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import rehypeSanitize from "rehype-sanitize";
import remarkGfm from "remark-gfm";
import { fenceLanguage } from "../lib/code-languages";
import { cx } from "../lib/cx";
import { isWebLink } from "../lib/guards";
import { splitMentions } from "../lib/mentions";
import { linearReference, referenceFromUrl, splitReferences } from "../lib/references";
import { visualizationKind } from "../lib/visualizations";
import { Avatar } from "./avatar";
import { CodeBlock, type CodeBlockLabels } from "./code-block";
import { useResolveMention } from "./mention-context";
import {
	ReferenceLink,
	ReferenceStatePill,
	type ReferenceStates,
	referenceText,
	useReferenceStates,
} from "./reference-link";
import { Visualization, type VisualizationLabels } from "./visualization";

/** Translated copy for what a body draws: diagrams and charts, and code blocks. */
export interface MarkdownLabels extends VisualizationLabels, CodeBlockLabels {
	/** The link text of a comment on a pull request or issue: "acme/web-app#12 (comment)". */
	readonly commentOn: (label: string) => string;
}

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

/**
 * Turns pull request, issue, comment and commit references in text into `<a data-reference>` (#267); runs after
 * sanitizing, so only it (and the autolinker, which the `a` component below checks) creates those. Never inside code
 * or an existing link. The href is rebuilt from the parsed parts when drawn, not taken from the text.
 */
function rehypeReferences(
	repo: string | null | undefined,
	linear: ReadonlyMap<string, string>,
	labels: MarkdownLabels,
) {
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
			return splitReferences((child as HastText).value, { repo, linear }).map((segment) =>
				segment.kind === "text"
					? { type: "text", value: segment.text }
					: {
							type: "element",
							tagName: "a",
							properties: {
								href: segment.reference.url,
								dataReference: "",
								...(segment.reference.kind === "linear"
									? { dataLinear: segment.reference.key }
									: {}),
							},
							children: [
								{ type: "text", value: referenceText(segment.reference, labels.commentOn) },
							],
						},
			);
		});
	};
	return () => (tree: HastNode) => visit(tree);
}

/** The text of a hast subtree, such as the code inside a fenced block. */
function textOf(node: HastNode): string {
	if (node.type === "text") {
		return (node as HastText).value;
	}
	return "children" in node && node.children ? node.children.map(textOf).join("") : "";
}

const chipClass =
	"rounded-full bg-accent-soft px-1.5 py-0.5 font-medium text-accent-strong text-sm";

/**
 * A mention: the text as written, and for an agent its hexagon, its owner and, on hover, whose agent it is, whether it
 * was written as the handle or as the mention name (ADR-0027: an agent never shows as a bare name).
 */
export function MentionChip({
	name,
	children,
	...props
}: ComponentProps<"span"> & { name: string }) {
	const agent = useResolveMention()(name);
	if (!agent) {
		return (
			<span {...props} className={chipClass}>
				{children}
			</span>
		);
	}
	return (
		<span
			{...props}
			title={agent.title}
			className={cx(chipClass, "inline-flex items-center gap-1")}
		>
			<span className="flex [&>svg]:h-3.5 [&>svg]:w-3">
				<Avatar shape="hexagon" />
			</span>
			<span>{children}</span>
			{agent.byline && <span className="font-normal text-ink-muted">{agent.byline}</span>}
		</span>
	);
}

const components: Components = {
	span: ({ node: _node, ...props }) =>
		"data-mention" in props ? (
			<MentionChip {...props} name={String(props["data-mention"])} />
		) : (
			<span {...props} />
		),
	// Inline code only: fenced blocks are drawn whole by `pre` below.
	code: ({ node: _node, className, ...props }) => (
		<code
			{...props}
			className={cx("rounded bg-surface-sunken px-1 py-0.5 font-mono text-[0.9em]", className)}
		/>
	),
	p: ({ node: _node, ...props }) => <p {...props} />,
	h1: ({ node: _node, ...props }) => <h1 {...props} className={"font-semibold text-xl"} />,
	h2: ({ node: _node, ...props }) => <h2 {...props} className={"font-semibold text-lg"} />,
	h3: ({ node: _node, ...props }) => <h3 {...props} className={"font-semibold"} />,
	h4: ({ node: _node, ...props }) => <h4 {...props} className={"font-semibold"} />,
	h5: ({ node: _node, ...props }) => <h5 {...props} className={"font-semibold"} />,
	h6: ({ node: _node, ...props }) => <h6 {...props} className={"font-semibold"} />,
	ul: ({ node: _node, ...props }) => <ul {...props} className={"list-disc pl-6"} />,
	ol: ({ node: _node, ...props }) => <ol {...props} className={"list-decimal pl-6"} />,
	blockquote: ({ node: _node, ...props }) => (
		<blockquote {...props} className={"border-line border-l-4 pl-3 text-ink-muted"} />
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
		a: ({ node: _node, children, ...props }) => {
			// A reference the plugin made, or a bare pull request URL the autolinker made: the short form, opened through
			// the app. A link with its own text stays as written.
			const reference = props.href
				? "data-linear" in props
					? linearReference(props.href, props["data-linear"])
					: referenceFromUrl(props.href)
				: null;
			const bare = typeof children === "string" && children === props.href;
			if (reference && ("data-reference" in props || bare)) {
				return (
					<>
						<ReferenceLink
							reference={reference}
							text={
								typeof children === "string" && !bare
									? children
									: referenceText(reference, labels.commentOn)
							}
							className="text-accent-strong underline"
						/>
						<ReferenceStatePill reference={reference} />
					</>
				);
			}
			return (
				<a
					{...props}
					target="_blank"
					rel="noopener noreferrer"
					className="text-accent-strong underline"
				>
					{children}
				</a>
			);
		},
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
	/** The thread's repo (`github.com/acme/web-app`), which a bare `#12` refers to. Without one it stays text. */
	readonly repo?: string | null;
}

/** The Linear issues of the thread the hub knows (#643): `linearItemKey` → the issue's page. */
function linearIssuesOf(states: ReferenceStates): ReadonlyMap<string, string> {
	const out = new Map<string, string>();
	for (const [key, state] of Object.entries(states)) {
		if (key.startsWith("linear:") && state.url && isWebLink(state.url)) {
			out.set(key, state.url);
		}
	}
	return out;
}

/** A message body: sanitized Markdown with mention chips, diagrams and charts. */
export function Markdown({ body, labels, repo, className, ...props }: MarkdownProps) {
	// Stable while the labels are (markdownLabels() gives the same object every time): a new `pre` component would
	// redraw every diagram and code block on each render.
	const withBlocks = useMemo(() => componentsWithBlocks(labels), [labels]);
	const states = useReferenceStates();
	const linear = useMemo(() => linearIssuesOf(states), [states]);
	const references = useMemo(() => rehypeReferences(repo, linear, labels), [repo, linear, labels]);
	return (
		<div className={cx("flex flex-col gap-2 break-words", className)} {...props}>
			<ReactMarkdown
				remarkPlugins={[remarkGfm]}
				rehypePlugins={[rehypeSanitize, rehypeMentions, references]}
				components={withBlocks}
			>
				{body}
			</ReactMarkdown>
		</div>
	);
}
