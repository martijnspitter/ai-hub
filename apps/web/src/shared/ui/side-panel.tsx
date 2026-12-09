import type { ComponentProps } from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";

/**
 * The side panel (Quiet's details panel): 288px on the `panel` surface with a hairline on its left, sections with plain
 * headings. It is where later artifacts open (`?panel=` in the URL, docs/design/05); it never holds the only way to do something a key can't.
 */
export function SidePanel({
	className,
	sheet,
	contained,
	...props
}: ComponentProps<"aside"> & {
	/** Below `xl` the panel is a sheet over the page (fixed at its right edge) instead of beside it. */
	readonly sheet?: boolean;
	/** The panel does not scroll: its content does (a `FoldStack`, #549), so nothing in it leaves the screen. */
	readonly contained?: boolean;
}) {
	return (
		<aside
			className={cx(
				"flex w-(--size-side-panel) shrink-0 flex-col border-line border-l bg-panel p-4",
				contained ? "gap-2 overflow-hidden" : "gap-5 overflow-y-auto",
				sheet && "max-xl:fixed max-xl:inset-y-0 max-xl:right-0 max-xl:z-20 max-xl:shadow-lg",
				className,
			)}
			{...props}
		/>
	);
}

export interface SidePanelSectionProps extends Omit<ComponentProps<"section">, "title"> {
	readonly title: string;
	/**
	 * Makes the section fold: its heading becomes a button (`aria-expanded`) with a chevron. The caller owns and
	 * remembers the state, and says what the button does to assistive technology (`foldLabel`).
	 */
	readonly fold?: {
		readonly folded: boolean;
		readonly foldLabel: string;
		readonly onToggle: () => void;
	};
}

/** One section of a side panel: a plain heading (a fold button when it can fold) and its content. */
export function SidePanelSection({
	title,
	fold,
	className,
	children,
	...props
}: SidePanelSectionProps) {
	const chevron = fold?.folded ? "chevronRight" : "chevronDown";
	return (
		<section className={cx("flex flex-col gap-2", className)} {...props}>
			{fold ? (
				<h3 className="font-medium text-ink-muted text-xs">
					<button
						type="button"
						aria-expanded={!fold.folded}
						aria-label={fold.foldLabel}
						onClick={fold.onToggle}
						className="flex items-center gap-1 rounded-control hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
					>
						<Icon name={chevron} className="size-3" />
						{title}
					</button>
				</h3>
			) : (
				<h3 className="font-medium text-ink-muted text-xs">{title}</h3>
			)}
			{!fold?.folded && children}
		</section>
	);
}
