// A fenced code block (#161): a header with its language and a copy button, the code with syntax highlighting (Shiki,
// loaded lazily), horizontal scroll instead of wrapping, and long blocks folded. Until the highlighting is ready the
// same lines show as plain text in the same boxes, so nothing shifts when the colours arrive.
import { createContext, type ReactNode, use, useEffect, useMemo, useState } from "react";
import { codeLanguage, diffLineKind } from "../lib/code-languages";
import { cx } from "../lib/cx";
import type { CodeToken } from "./code-highlighter";
import { ScrollArea, scrollSurfaceClass } from "./scroll-area";

/** Translated copy for code blocks; shared never translates itself. */
export interface CodeBlockLabels {
	/** The copy button. */
	readonly copyCode: string;
	/** The copy button for two seconds after copying. */
	readonly codeCopied: string;
	/** The label of a fence without a language. */
	readonly plainText: string;
	/** The button that unfolds a long block: "Show 36 more lines". */
	readonly showMoreLines: (count: number) => string;
}

/** Blocks longer than this many lines fold; the rest shows on request. */
const foldAfterLines = 24;

/** How long the copy button says the code was copied. */
const copiedForMs = 2000;

/** What copying means: the app puts the code on the clipboard (through an action); true when it worked. */
const CodeCopyContext = createContext<((code: string) => Promise<boolean>) | null>(null);

export function CodeCopyContextProvider({
	copy,
	children,
}: {
	copy: (code: string) => Promise<boolean>;
	children: ReactNode;
}) {
	return <CodeCopyContext value={copy}>{children}</CodeCopyContext>;
}

export interface CodeBlockProps {
	/** The code, without the fence's final newline. */
	readonly code: string;
	/** The fence's language as written (`go`, `ts`, `klingon`); null for an unlabelled fence. */
	readonly language: string | null;
	readonly labels: CodeBlockLabels;
}

const diffLine = {
	added: "bg-success-soft",
	removed: "bg-danger-soft",
} as const;

export function CodeBlock({ code, language, labels }: CodeBlockProps) {
	const grammar = codeLanguage(language);
	const lines = useMemo(() => code.split("\n").map((text, number) => ({ number, text })), [code]);
	// Tokens belong to the code they were made for: a newer code shows plain until its own are ready.
	const [highlighted, setHighlighted] = useState<{ code: string; tokens: CodeToken[][] } | null>(
		null,
	);
	const [copied, setCopied] = useState(false);
	const [unfolded, setUnfolded] = useState(false);

	useEffect(() => {
		if (!grammar) {
			return;
		}
		let cancelled = false;
		import("./code-highlighter")
			.then(({ highlightCode }) => highlightCode(code, grammar))
			.then(
				(tokens) => {
					if (!cancelled) {
						setHighlighted({ code, tokens });
					}
				},
				// It stays plain text: still readable, just not coloured.
				() => undefined,
			);
		return () => {
			cancelled = true;
		};
	}, [code, grammar]);

	useEffect(() => {
		if (!copied) {
			return;
		}
		const timer = window.setTimeout(() => setCopied(false), copiedForMs);
		return () => window.clearTimeout(timer);
	}, [copied]);

	const copyCode = use(CodeCopyContext);
	const copy = () => {
		void copyCode?.(code).then((ok) => setCopied(ok));
	};

	const tokens = highlighted?.code === code ? highlighted.tokens : null;
	const hidden = unfolded ? 0 : Math.max(lines.length - foldAfterLines, 0);
	const shown = hidden > 0 ? lines.slice(0, foldAfterLines) : lines;

	return (
		<div
			data-code-block={grammar ?? "text"}
			data-highlighted={tokens !== null}
			className={cx(
				"overflow-hidden rounded-control border border-line bg-surface-sunken text-sm",
				scrollSurfaceClass.sunken,
			)}
		>
			<div className="flex items-center justify-between gap-2 border-line border-b py-1 pr-1 pl-3 text-ink-muted text-xs">
				<span className="font-mono">{language ?? labels.plainText}</span>
				<button
					type="button"
					onClick={copy}
					className="rounded-control px-2 py-1 font-medium hover:bg-surface hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
				>
					<span aria-live="polite">{copied ? labels.codeCopied : labels.copyCode}</span>
				</button>
			</div>
			<ScrollArea axis="x" viewportClassName="py-2">
				<pre className="font-mono text-[0.8125rem] text-code-foreground leading-5">
					<code className="block w-max min-w-full">
						{shown.map((line) => {
							const kind = grammar === "diff" ? diffLineKind(line.text) : null;
							return (
								<span
									key={line.number}
									data-diff={kind ?? undefined}
									className={cx("block min-h-5 px-3", kind && diffLine[kind])}
								>
									{tokens?.[line.number]
										? tokens[line.number]?.map((token, index) => (
												<span
													// Tokens of a line never reorder: their position is their identity.
													// biome-ignore lint/suspicious/noArrayIndexKey: see above
													key={index}
													style={{ color: token.color }}
													className={cx(token.italic && "italic", token.bold && "font-semibold")}
												>
													{token.content}
												</span>
											))
										: line.text}
								</span>
							);
						})}
					</code>
				</pre>
			</ScrollArea>
			{hidden > 0 && (
				<button
					type="button"
					onClick={() => setUnfolded(true)}
					className="w-full border-line border-t px-3 py-1.5 text-left font-medium text-accent-strong text-xs hover:bg-surface focus-visible:outline-2 focus-visible:outline-focus"
				>
					{labels.showMoreLines(hidden)}
				</button>
			)}
		</div>
	);
}
