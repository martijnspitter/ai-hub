import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";

export interface FactsCardRow {
	readonly key: string;
	readonly label: string;
	readonly value: string;
	/** An http(s) URL the value links to, or null. */
	readonly link: string | null;
}

export interface FactsCardProps extends Omit<ComponentProps<"section">, "title"> {
	readonly title: string | null;
	readonly rows: readonly FactsCardRow[];
}

/** The `facts@1` card (ADR-0026): an optional title over labelled values, labels in one column. */
export function FactsCardView({ title, rows, className, ...props }: FactsCardProps) {
	return (
		<section
			data-card="facts@1"
			className={cx(
				"max-w-xl rounded-panel border border-line bg-surface-sunken px-3 py-2 text-sm",
				className,
			)}
			{...props}
		>
			{title && <h4 className="mb-1 font-medium">{title}</h4>}
			<dl className="grid grid-cols-[max-content_minmax(0,1fr)] gap-x-4 gap-y-0.5">
				{rows.map((row) => (
					<div key={row.key} className="contents">
						<dt className="text-ink-muted">{row.label}</dt>
						<dd className="break-words">
							{row.link ? (
								<a
									href={row.link}
									target="_blank"
									rel="noopener noreferrer"
									className="text-accent-strong underline"
								>
									{row.value}
								</a>
							) : (
								row.value
							)}
						</dd>
					</div>
				))}
			</dl>
		</section>
	);
}
