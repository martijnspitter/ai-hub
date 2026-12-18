import { cx } from "@/shared/lib/cx";
import type { CodeToken } from "@/shared/ui/code-highlighter";
import { ScrollIntoViewWhen } from "@/shared/ui/scroll-into-view";
import { SyntaxHighlight, TokenText } from "@/shared/ui/syntax-highlight";
import type { DiffCellViewModel, DiffHunkViewModel } from "../types/diff-code.types";

type Tokens = readonly (readonly CodeToken[])[] | null;

// Rows are 20px and never wrap (the stream reserves a file's height before it draws it, `diff-files.mapper.ts`).
const rowBackground = {
	added: "bg-diff-added",
	removed: "bg-diff-removed",
	context: "bg-surface",
} as const;
const gutterBackground = {
	added: "bg-diff-added-gutter",
	removed: "bg-diff-removed-gutter",
	context: "bg-surface-sunken",
} as const;
const signColour = {
	added: "text-diff-added-ink",
	removed: "text-diff-removed-ink",
	context: "text-diff-number",
} as const;

const numberCell = "h-5 w-12 min-w-12 select-none px-2 text-right align-top text-diff-number";

function Code({ cell, tokens }: { cell: DiffCellViewModel; tokens: Tokens }) {
	return <TokenText tokens={tokens?.[cell.lineIndex]} text={cell.text} />;
}

/** One hunk: its `@@` line and its rows, one column (unified) or two (split). Highlighted when the grammar is ready. */
export function DiffHunkView({
	hunk,
	language,
}: {
	hunk: DiffHunkViewModel;
	language: string | null;
}) {
	return (
		<ScrollIntoViewWhen
			active={hunk.current}
			data-diff-hunk={hunk.current ? "current" : ""}
			className={cx(
				"w-full scroll-mt-10",
				hunk.current && "outline-2 -outline-offset-2 outline-focus",
			)}
		>
			<div className="flex h-6 items-center bg-accent-soft px-3 font-mono text-ink-muted text-xs">
				{hunk.header}
			</div>
			<SyntaxHighlight code={hunk.code} language={language}>
				{(tokens) => (
					<table
						aria-label={hunk.header}
						data-highlighted={tokens !== null}
						className="w-full border-collapse font-mono text-xs leading-5"
					>
						<tbody>
							{hunk.rows.map((row) =>
								row.layout === "unified" ? (
									<tr key={row.key} className={rowBackground[row.cell.kind]}>
										<td className={cx(numberCell, gutterBackground[row.cell.kind])}>
											{row.oldNumber}
										</td>
										<td className={cx(numberCell, gutterBackground[row.cell.kind])}>
											{row.cell.number}
										</td>
										<td
											className={cx(
												"h-5 w-5 min-w-5 select-none text-center align-top",
												signColour[row.cell.kind],
												gutterBackground[row.cell.kind],
											)}
										>
											{row.cell.sign}
										</td>
										<td
											data-diff-line={row.cell.kind}
											className="h-5 whitespace-pre px-2 align-top text-code-foreground"
										>
											<Code cell={row.cell} tokens={tokens} />
										</td>
									</tr>
								) : (
									<tr key={row.key}>
										<SplitSide cell={row.left} tokens={tokens} />
										<SplitSide cell={row.right} tokens={tokens} />
									</tr>
								),
							)}
						</tbody>
					</table>
				)}
			</SyntaxHighlight>
		</ScrollIntoViewWhen>
	);
}

/** One side of a split row: the number, then the sign and the code; a blank side where the other side has the line. */
function SplitSide({ cell, tokens }: { cell: DiffCellViewModel | null; tokens: Tokens }) {
	if (!cell) {
		return (
			<>
				<td className={cx(numberCell, "bg-surface-sunken")} />
				<td className="h-5 w-1/2 bg-surface-sunken" />
			</>
		);
	}
	return (
		<>
			<td className={cx(numberCell, gutterBackground[cell.kind])}>{cell.number}</td>
			<td
				data-diff-line={cell.kind}
				className={cx(
					"h-5 w-1/2 whitespace-pre px-2 align-top text-code-foreground",
					rowBackground[cell.kind],
				)}
			>
				<span
					className={cx("mr-2 inline-block w-3 select-none text-center", signColour[cell.kind])}
				>
					{cell.sign}
				</span>
				<Code cell={cell} tokens={tokens} />
			</td>
		</>
	);
}
