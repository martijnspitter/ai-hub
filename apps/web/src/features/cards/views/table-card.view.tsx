import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";
import { ScrollArea, scrollSurfaceClass } from "@/shared/ui/scroll-area";

interface TableCardRow {
	readonly key: string;
	readonly cells: readonly string[];
}

export interface TableCardProps extends ComponentProps<"section"> {
	readonly caption: string | null;
	readonly columns: readonly string[];
	readonly rows: readonly TableCardRow[];
}

/** The `table@1` card (ADR-0026, #89): an optional caption over columns and rows of short text. */
export function TableCardView({ caption, columns, rows, className, ...props }: TableCardProps) {
	return (
		<section
			data-card="table@1"
			className={cx(
				"max-w-full rounded-panel border border-line bg-surface-sunken text-sm",
				scrollSurfaceClass.sunken,
				className,
			)}
			{...props}
		>
			<ScrollArea axis="x" viewportClassName="px-3 py-2">
				<table className="border-collapse">
					{caption && <caption className="mb-1 text-left font-medium">{caption}</caption>}
					<thead>
						<tr>
							{columns.map((column, index) => (
								<th
									// biome-ignore lint/suspicious/noArrayIndexKey: columns have no id; their order is fixed
									key={index}
									scope="col"
									className="border-line border-b pr-4 pb-0.5 text-left font-medium text-ink-muted"
								>
									{column}
								</th>
							))}
						</tr>
					</thead>
					<tbody>
						{rows.map((row) => (
							<tr key={row.key}>
								{row.cells.map((cell, index) => (
									// biome-ignore lint/suspicious/noArrayIndexKey: cells have no id; their order is fixed
									<td key={index} className="break-words pt-0.5 pr-4 align-top">
										{cell}
									</td>
								))}
							</tr>
						))}
					</tbody>
				</table>
			</ScrollArea>
		</section>
	);
}
