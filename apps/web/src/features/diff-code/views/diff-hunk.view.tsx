import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import type { CodeToken } from "@/shared/ui/code-highlighter";
import { ScrollIntoViewWhen } from "@/shared/ui/scroll-into-view";
import { SyntaxHighlight, TokenText } from "@/shared/ui/syntax-highlight";
import type { DiffCellViewModel, DiffHunkViewModel, DiffLineRef } from "../types/diff-code.types";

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

/** What picking a line or a hunk does (#444): `extend` is the shift key, which grows a range from the line already picked. */
export interface DiffHunkHandlers {
	readonly onSelectLine: (ref: DiffLineRef, extend: boolean) => void;
	readonly onSelectHunk: (id: string) => void;
}

/** What a hunk draws under its rows: a view of the caller's (inline comments), by the lines of a row and by the hunk. */
export interface DiffHunkBelow {
	readonly row: (refs: readonly DiffLineRef[]) => ReactNode;
	readonly hunk: (id: string) => ReactNode;
}

const selectedBackground = "bg-accent-soft";

const numberCell = "h-5 w-12 min-w-12 select-none px-2 text-right align-top text-diff-number";

function Code({ cell, tokens }: { cell: DiffCellViewModel; tokens: Tokens }) {
	return <TokenText tokens={tokens?.[cell.lineIndex]} text={cell.text} />;
}

/** A line number that picks its line (shift extends a range); a plain number where nothing can be picked. */
function LineNumber({
	cell,
	number,
	handlers,
}: {
	cell: DiffCellViewModel;
	number: number | null;
	handlers: DiffHunkHandlers | undefined;
}) {
	if (!handlers || number === null) {
		return <>{number}</>;
	}
	return (
		<button
			type="button"
			data-diff-select={`${cell.ref.side}:${cell.ref.line}`}
			aria-pressed={cell.selected}
			aria-label={translate("diffCode.selectLine", {
				line: String(cell.ref.line),
				side: translate(cell.ref.side === "old" ? "diffCode.side.old" : "diffCode.side.new"),
			})}
			onClick={(event) => handlers.onSelectLine(cell.ref, event.shiftKey)}
			className="h-5 w-full cursor-pointer text-right hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:min-w-9"
		>
			{number}
		</button>
	);
}

/** A row's line refs: where a comment under it is looked up (a context line is on both sides). */
function refsOf(row: DiffHunkViewModel["rows"][number]): readonly DiffLineRef[] {
	if (row.layout === "split") {
		return [row.left?.ref, row.right?.ref].filter((ref): ref is DiffLineRef => ref !== undefined);
	}
	return row.cell.kind === "context" && row.oldNumber !== null
		? [row.cell.ref, { side: "old", line: row.oldNumber }]
		: [row.cell.ref];
}

/** What sits under a row: a row of its own across the table, whose content sticks to the left edge of what is on screen. */
function BelowRow({ content }: { content: ReactNode }) {
	return (
		<tr data-diff-below>
			<td colSpan={4} className="p-0">
				<div className="sticky left-0 w-[min(100cqw,48rem)] min-w-0 max-w-full whitespace-normal font-sans text-sm">
					{content}
				</div>
			</td>
		</tr>
	);
}

/**
 * One hunk: its `@@` line and its rows, one column (unified) or two (split). Highlighted when the grammar is ready.
 * With `handlers` a line number picks its line and the `@@` line picks the hunk, to comment on (#444); `below` draws what
 * the caller keeps under a row or under the `@@` line (the comment box, the threads).
 */
export function DiffHunkView({
	hunk,
	language,
	handlers,
	below,
}: {
	hunk: DiffHunkViewModel;
	language: string | null;
	handlers?: DiffHunkHandlers;
	below?: DiffHunkBelow;
}) {
	const header = (
		<div
			className={cx(
				"flex h-6 items-center px-3 font-mono text-ink-muted text-xs",
				hunk.selected ? selectedBackground : "bg-accent-soft",
			)}
		>
			{handlers ? (
				<button
					type="button"
					data-diff-select-hunk={hunk.id}
					aria-pressed={hunk.selected}
					aria-label={translate("diffCode.selectHunk", { hunk: hunk.header })}
					onClick={() => handlers.onSelectHunk(hunk.id)}
					className="h-full min-w-0 flex-1 cursor-pointer truncate text-left hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
				>
					{hunk.header}
				</button>
			) : (
				hunk.header
			)}
		</div>
	);
	const underHeader = below?.hunk(hunk.id);
	return (
		<ScrollIntoViewWhen
			active={hunk.current}
			data-diff-hunk={hunk.current ? "current" : ""}
			className={cx(
				"w-full scroll-mt-10",
				hunk.current && "outline-2 -outline-offset-2 outline-focus",
			)}
		>
			{header}
			{underHeader && (
				<div className="sticky left-0 w-[min(100cqw,48rem)] max-w-full text-sm">{underHeader}</div>
			)}
			<SyntaxHighlight code={hunk.code} language={language}>
				{(tokens) => (
					<table
						aria-label={hunk.header}
						data-highlighted={tokens !== null}
						className="w-full border-collapse font-mono text-xs leading-5"
					>
						<tbody>
							{hunk.rows.flatMap((row) => {
								const under = below?.row(refsOf(row));
								const cells =
									row.layout === "unified" ? (
										<tr
											key={row.key}
											data-selected={row.cell.selected ? "true" : undefined}
											className={
												row.cell.selected ? selectedBackground : rowBackground[row.cell.kind]
											}
										>
											<td
												className={cx(
													numberCell,
													row.cell.selected ? selectedBackground : gutterBackground[row.cell.kind],
												)}
											>
												{row.cell.ref.side === "old" ? (
													<LineNumber cell={row.cell} number={row.oldNumber} handlers={handlers} />
												) : (
													row.oldNumber
												)}
											</td>
											<td
												className={cx(
													numberCell,
													row.cell.selected ? selectedBackground : gutterBackground[row.cell.kind],
												)}
											>
												{row.cell.ref.side === "new" ? (
													<LineNumber
														cell={row.cell}
														number={row.cell.number}
														handlers={handlers}
													/>
												) : (
													row.cell.number
												)}
											</td>
											<td
												className={cx(
													"h-5 w-5 min-w-5 select-none text-center align-top",
													signColour[row.cell.kind],
													row.cell.selected ? selectedBackground : gutterBackground[row.cell.kind],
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
											<SplitSide cell={row.left} tokens={tokens} handlers={handlers} />
											<SplitSide cell={row.right} tokens={tokens} handlers={handlers} />
										</tr>
									);
								return under
									? [cells, <BelowRow key={`${row.key}:below`} content={under} />]
									: [cells];
							})}
						</tbody>
					</table>
				)}
			</SyntaxHighlight>
		</ScrollIntoViewWhen>
	);
}

/** One side of a split row: the number, then the sign and the code; a blank side where the other side has the line. */
function SplitSide({
	cell,
	tokens,
	handlers,
}: {
	cell: DiffCellViewModel | null;
	tokens: Tokens;
	handlers: DiffHunkHandlers | undefined;
}) {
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
			<td
				className={cx(numberCell, cell.selected ? selectedBackground : gutterBackground[cell.kind])}
			>
				<LineNumber cell={cell} number={cell.number} handlers={handlers} />
			</td>
			<td
				data-diff-line={cell.kind}
				data-selected={cell.selected ? "true" : undefined}
				className={cx(
					"h-5 w-1/2 whitespace-pre px-2 align-top text-code-foreground",
					cell.selected ? selectedBackground : rowBackground[cell.kind],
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
