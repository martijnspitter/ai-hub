import type { ReactNode } from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";

export interface NavSectionProps {
	/** The section's heading. */
	readonly title: string;
	/** What the fold button says to assistive technology ("Fold Channels"): the caller translates. */
	readonly foldLabel: string;
	readonly folded: boolean;
	readonly onToggle: () => void;
	/** A link or button at the heading's end ("New"). */
	readonly action?: ReactNode;
	readonly className?: string;
	readonly children: ReactNode;
}

/** A sidebar section that folds: a heading with a chevron (a button, `aria-expanded`), then its rows. */
export function NavSection({
	title,
	foldLabel,
	folded,
	onToggle,
	action,
	className,
	children,
}: NavSectionProps) {
	return (
		<section className={cx("flex flex-col gap-0.5", className)}>
			<header className="flex items-center justify-between px-2">
				<button
					type="button"
					aria-expanded={!folded}
					aria-label={foldLabel}
					onClick={onToggle}
					className="flex items-center gap-1 rounded-control font-medium text-ink-muted text-xs hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
				>
					<Icon name={folded ? "chevronRight" : "chevronDown"} className="size-3" />
					<h2>{title}</h2>
				</button>
				{action}
			</header>
			{!folded && children}
		</section>
	);
}
