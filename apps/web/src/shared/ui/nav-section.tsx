import type { ReactNode } from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";
import { type NavLevel, NavRow, navRowControl } from "./nav-row";

export interface NavSectionProps {
	/** The section's heading. */
	readonly title: string;
	/** What the fold button says to assistive technology ("Fold Channels"): the caller translates. */
	readonly foldLabel: string;
	readonly folded: boolean;
	readonly onToggle: () => void;
	/** Where the heading sits in the sidebar's grid (default 0): its chevron is in the slot, its text in the label column. */
	readonly level?: NavLevel;
	/** A link or button at the heading's end ("New"). */
	readonly action?: ReactNode;
	readonly className?: string;
	readonly children: ReactNode;
}

/** A sidebar section that folds: a heading row with a chevron (a button, `aria-expanded`), then its rows. */
export function NavSection({
	title,
	foldLabel,
	folded,
	onToggle,
	level = 0,
	action,
	className,
	children,
}: NavSectionProps) {
	return (
		<section className={cx("flex flex-col gap-0.5", className)}>
			<NavRow
				level={level}
				className="text-xs"
				lead={<Icon name={folded ? "chevronRight" : "chevronDown"} className="size-3" />}
				trail={action}
			>
				<button
					type="button"
					aria-expanded={!folded}
					aria-label={foldLabel}
					onClick={onToggle}
					className={cx(
						navRowControl,
						"rounded-control text-left font-medium focus-visible:outline-2 focus-visible:outline-focus",
					)}
				>
					<h2 className="truncate">{title}</h2>
				</button>
			</NavRow>
			{!folded && children}
		</section>
	);
}
