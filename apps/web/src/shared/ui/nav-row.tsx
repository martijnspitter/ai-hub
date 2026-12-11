import type { ReactNode } from "react";
import { cx } from "../lib/cx";

/** How far a row steps in: 0 is the sidebar's top level, 1 and 2 are its children and grandchildren (docs/design/04 §sidebar). */
export type NavLevel = 0 | 1 | 2;

/** The row's left padding per level: 8px (`px-2`), then 16px more for each step. The label column follows from it. */
const LEVEL_PADDING: Record<NavLevel, string> = {
	0: "pl-2",
	1: "pl-6",
	2: "pl-10",
};

/**
 * The class of the link or button a `NavRow` holds. It stretches over the whole row (its `::after`), so a click on the
 * row's padding, the icon or the empty slot is a click on it; the slot's and the trail's own controls sit above it.
 */
export const navRowControl =
	"flex min-w-0 flex-1 items-center justify-between gap-2 py-1 after:absolute after:inset-0";

export interface NavRowProps {
	/** How far the row steps in: its slot sits at 8, 24 or 40px and its label at 32, 48 or 64px. */
	readonly level: NavLevel;
	/** The 16px slot before the label: an icon, a fold chevron, or nothing (the slot stays so the labels line up). */
	readonly lead?: ReactNode;
	/** What sits at the row's right edge: an unread badge, a mention dot, a menu, a star. Controls here stay clickable. */
	readonly trail?: ReactNode;
	readonly className?: string;
	/** The link or button: it is the label column. Give it `navRowControl`. */
	readonly children: ReactNode;
}

/**
 * The one way to draw a sidebar row. Every row is the same grid: `pr-2`, a 16px slot, `gap-2`, the label, the trail; a
 * level steps in by padding, so the hover and selected backgrounds (set once here, on the row, and read from the
 * link's `aria-current`) span the full width at every level and only the content moves.
 */
export function NavRow({ level, lead, trail, className, children }: NavRowProps) {
	return (
		<div
			data-nav-level={level}
			className={cx(
				"relative flex min-w-0 items-center gap-2 rounded-control pr-2 text-ink-muted",
				LEVEL_PADDING[level],
				"hover:bg-hover hover:text-ink",
				"has-[[aria-current=page]]:bg-selected has-[[aria-current=page]]:font-medium has-[[aria-current=page]]:text-ink",
				className,
			)}
		>
			<span
				data-nav-slot
				className="pointer-events-none relative z-10 flex size-4 shrink-0 items-center justify-center"
			>
				{lead}
			</span>
			<div data-nav-label className="flex min-w-0 flex-1 items-center">
				{children}
			</div>
			{trail && <span className="relative z-10 flex shrink-0 items-center gap-1">{trail}</span>}
		</div>
	);
}
