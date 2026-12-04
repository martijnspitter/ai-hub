import type { ComponentProps, ReactNode } from "react";
import { cx } from "../lib/cx";
import { Selectable, type SelectableProps } from "./selectable";

/** A list of rows (the inbox, work in progress, threads, channels): dense rows on hairlines, never zebra-striped. */
export function List({ className, ...props }: ComponentProps<"ul">) {
	return <ul className={cx("flex flex-col", className)} {...props} />;
}

/** A group heading inside a list's page: plain text, not capitals. */
export function ListHeading({ className, ...props }: ComponentProps<"h2">) {
	return (
		<h2 className={cx("px-2 pt-3 pb-1 font-medium text-ink-muted text-xs", className)} {...props} />
	);
}

/**
 * One row, selectable by the list's selection model (#222): the selected row is `selected` with the focus outline,
 * the target of `j`/`k` and the row's own actions; `enter` opens it.
 */
export function ListRow({ className, ...props }: SelectableProps) {
	return (
		<Selectable
			className={cx(
				"border-line-soft border-b px-2 py-1 hover:bg-hover data-[selected=true]:bg-selected",
				className,
			)}
			{...props}
		/>
	);
}

export interface ListRowContentProps {
	/** An avatar or an icon. */
	readonly leading?: ReactNode;
	readonly title: ReactNode;
	/** One muted second line. */
	readonly subtitle?: ReactNode;
	/** Time, a `Badge`, the row's buttons. */
	readonly meta?: ReactNode;
	readonly className?: string;
}

/** The layout of a row: a leading mark, a title that truncates over a muted line, trailing meta. */
export function ListRowContent({ leading, title, subtitle, meta, className }: ListRowContentProps) {
	return (
		<div className={cx("flex items-center gap-2", className)}>
			{leading}
			<div className="flex min-w-0 flex-1 flex-col">
				<span className="truncate">{title}</span>
				{subtitle && <span className="truncate text-ink-muted text-xs">{subtitle}</span>}
			</div>
			{meta && (
				<div className="flex shrink-0 items-center gap-2 text-ink-muted text-xs">{meta}</div>
			)}
		</div>
	);
}
