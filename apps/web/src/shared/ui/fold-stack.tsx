import {
	type ComponentProps,
	type CSSProperties,
	type ReactNode,
	useLayoutEffect,
	useRef,
	useState,
} from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";
import { ScrollArea } from "./scroll-area";

/** The smallest a long section's body gets before it scrolls, in px (a short one is never smaller than its content). */
const MIN_BODY = 120;
/** The least a body keeps when many long sections are open in a short panel (about two lines), so none is only a header. */
const FLOOR_BODY = 40;

interface FoldStackSection {
	readonly id: string;
	readonly title: string;
	/** What the fold button says to assistive technology ("Fold or open Progress"). */
	readonly foldLabel: string;
	readonly folded: boolean;
	readonly onToggle: () => void;
	/** Shown under the header while folded, full width (Progress keeps its counts and bar); a folded section is otherwise just its title. */
	readonly foldedSummary?: ReactNode;
	readonly body: ReactNode;
}

export interface FoldStackProps extends Omit<ComponentProps<"div">, "children"> {
	/** Fixed above the sections: it never folds and never scrolls away. */
	readonly head: ReactNode;
	readonly sections: readonly FoldStackSection[];
}

/**
 * The minimum height of each open body, by section id: its content when that is under 120px (a short section takes
 * what it needs, no empty space), else 120px. When the minimums don't fit the column, the long ones give way
 * equally, down to a floor, so every header stays on screen.
 */
function minimums(contents: ReadonlyMap<string, number>, available: number) {
	const wanted = new Map([...contents].map(([id, h]) => [id, Math.min(h, MIN_BODY)]));
	const total = [...wanted.values()].reduce((sum, h) => sum + h, 0);
	if (total <= available || available <= 0) return wanted;
	const scale = available / total;
	const shrunk = new Map(
		[...wanted].map(([id, h]) => [id, Math.max(Math.min(h, FLOOR_BODY), h * scale)]),
	);
	// The floors can still add up to more than there is: then everything gives way, a header on screen beats a body's floor.
	const sum = [...shrunk.values()].reduce((acc, h) => acc + h, 0);
	if (sum <= available) return shrunk;
	return new Map([...shrunk].map(([id, h]) => [id, (h * available) / sum]));
}

/**
 * A fixed head and folding sections that scroll inside (#549): a full-height column. The head and every section's
 * header are `flex-none`; an open section's body is a `ScrollArea` sized by its content (`flex: 0 1 auto`),
 * so the open sections share what the headers leave in proportion to their content: a short one takes only what it
 * needs, a long one scrolls, and none is smaller than 120px (or its content, when less). A header never leaves the screen.
 * CSS can't cap a minimum at the content, so a ResizeObserver measures each body's content and sets `--fold-min` on its section.
 * The caller owns the fold state and remembers it.
 */
export function FoldStack({ head, sections, className, ...props }: FoldStackProps) {
	const column = useRef<HTMLDivElement>(null);
	const [mins, setMins] = useState<ReadonlyMap<string, number>>(new Map());
	useLayoutEffect(() => {
		const root = column.current;
		if (!root) return;
		const measure = () => {
			const contents = new Map<string, number>();
			let headers = 0;
			for (const el of root.querySelectorAll<HTMLElement>("[data-section]")) {
				const header = el.querySelector<HTMLElement>(":scope > h3");
				const glance = el.querySelector<HTMLElement>(":scope > [data-fold-summary]");
				headers += (header?.offsetHeight ?? 0) + (glance?.offsetHeight ?? 0) + 1; // + its border
				const inner = el.querySelector<HTMLElement>("[data-fold-content]");
				if (inner && el.dataset.section) contents.set(el.dataset.section, inner.offsetHeight);
			}
			const next = minimums(contents, root.clientHeight - headers);
			setMins((prev) =>
				prev.size === next.size && [...next].every(([id, h]) => prev.get(id) === h) ? prev : next,
			);
		};
		measure();
		const observer = new ResizeObserver(measure);
		observer.observe(root);
		for (const el of root.querySelectorAll("[data-fold-content]")) observer.observe(el);
		return () => observer.disconnect();
	});
	return (
		<div className={cx("flex min-h-0 flex-1 flex-col", className)} {...props}>
			<div className="flex-none pb-3">{head}</div>
			<div ref={column} className="flex min-h-0 flex-1 flex-col border-line border-t">
				{sections.map((section) => (
					<section
						key={section.id}
						data-section={section.id}
						data-folded={section.folded}
						style={{ "--fold-min": `${mins.get(section.id) ?? MIN_BODY}px` } as CSSProperties}
						className={cx(
							"flex flex-col border-line border-b",
							section.folded
								? "flex-none"
								: "min-h-[calc(1.75rem+1px+var(--fold-min))] flex-[0_1_auto]",
						)}
					>
						<h3 className="flex min-h-7 flex-none items-center font-medium text-ink-muted text-xs">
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
						</h3>
						{section.folded && section.foldedSummary && (
							<div data-fold-summary={section.id} className="pb-2">
								{section.foldedSummary}
							</div>
						)}
						{!section.folded && (
							<ScrollArea
								data-fold-body={section.id}
								className="min-h-(--fold-min) flex-[0_1_auto]"
							>
								<div data-fold-content className="flex flex-col gap-2 pb-3">
									{section.body}
								</div>
							</ScrollArea>
						)}
					</section>
				))}
			</div>
		</div>
	);
}
