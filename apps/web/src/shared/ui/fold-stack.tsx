import type { ComponentProps, CSSProperties, ReactNode } from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";

/** The smallest a section's body gets before it scrolls: 120px, less when many sections are open in a short panel. */
const MIN_BODY = "7.5rem";
/** The least a body keeps even then (about two lines), so a section is never only a header. */
const FLOOR_BODY = "2.5rem";
/** A section's header: its height is what the sections' share of the height leaves out (`min-h-7`). */
const HEADER = "1.75rem";

interface FoldStackSection {
	readonly id: string;
	readonly title: string;
	/** What the fold button says to assistive technology ("Fold or open Progress"). */
	readonly foldLabel: string;
	readonly folded: boolean;
	readonly onToggle: () => void;
	/** Shown in the header while folded, beside the title (Progress keeps its bar); a folded section is otherwise just its title. */
	readonly foldedSummary?: ReactNode;
	readonly body: ReactNode;
}

export interface FoldStackProps extends Omit<ComponentProps<"div">, "children"> {
	/** Fixed above the sections: it never folds and never scrolls away. */
	readonly head: ReactNode;
	readonly sections: readonly FoldStackSection[];
}

/**
 * A fixed head and folding sections that scroll inside (#549): a full-height column. The head and every section's
 * header are `flex-none`; an open section's body is `min-h-0 overflow-y-auto`, and the open sections share what
 * the headers leave in proportion to their content, each keeping a minimum before it scrolls. A header never leaves the screen.
 * The caller owns the fold state and remembers it.
 */
export function FoldStack({ head, sections, className, ...props }: FoldStackProps) {
	const open = sections.filter((section) => !section.folded).length;
	// The minimum body: 120px, or an equal share of the height when that is less (so many open sections still fit).
	const style = {
		containerType: "size",
		"--fold-min": `clamp(${FLOOR_BODY}, calc((100cqh - ${sections.length} * ${HEADER}) / ${Math.max(open, 1)}), ${MIN_BODY})`,
	} as CSSProperties;
	return (
		<div className={cx("flex min-h-0 flex-1 flex-col", className)} {...props}>
			<div className="flex-none pb-3">{head}</div>
			<div style={style} className="flex min-h-0 flex-1 flex-col border-line border-t">
				{sections.map((section) => (
					<section
						key={section.id}
						data-section={section.id}
						data-folded={section.folded}
						className={cx(
							"flex flex-col border-line border-b",
							section.folded
								? "flex-none"
								: "min-h-[calc(1.75rem+var(--fold-min))] flex-[0_1_auto]",
						)}
					>
						<h3 className="flex min-h-7 flex-none items-center gap-3 font-medium text-ink-muted text-xs">
							<button
								type="button"
								aria-expanded={!section.folded}
								aria-label={section.foldLabel}
								onClick={section.onToggle}
								className="flex items-center gap-1 rounded-control py-1 hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11"
							>
								<Icon name={section.folded ? "chevronRight" : "chevronDown"} className="size-3" />
								{section.title}
							</button>
							{section.folded && section.foldedSummary}
						</h3>
						{!section.folded && (
							<div
								data-fold-body={section.id}
								className="flex min-h-(--fold-min) flex-col gap-2 overflow-y-auto pb-3"
							>
								{section.body}
							</div>
						)}
					</section>
				))}
			</div>
		</div>
	);
}
