import {
	type ComponentProps,
	type Ref,
	type RefCallback,
	type RefObject,
	useCallback,
	useLayoutEffect,
	useRef,
} from "react";
import { cx } from "../lib/cx";
import { fadeState } from "../lib/scroll-fade";

/** Which way it scrolls. */
export type ScrollAxis = "y" | "x";

/**
 * The surface an area sits on: its fades go from that colour to transparent, so they work in every theme. Without one
 * it inherits `--scroll-fade` from the surface around it (a person's message sets its tint, styles.css), else `surface`.
 */
export type ScrollSurface = "surface" | "panel" | "sidebar" | "sunken";

/** Whole class names (Tailwind only sees literal ones): each sets the fades' colour for everything inside. */
export const scrollSurfaceClass: Record<ScrollSurface, string> = {
	surface: "[--scroll-fade:var(--color-surface)]",
	panel: "[--scroll-fade:var(--color-panel)]",
	sidebar: "[--scroll-fade:var(--color-sidebar)]",
	sunken: "[--scroll-fade:var(--color-surface-sunken)]",
};

/**
 * The classes of an element that scrolls (#754): it scrolls on its axis with the platform's scroll bar hidden, and is
 * the containing block of anything positioned inside it (a hidden label), so nothing in it can stick out of the frame. Only for a primitive that must own its scrolling element (a Base UI list);
 * everything else uses `ScrollArea`. Pair it with `ScrollFades`.
 */
export const scrollViewportClass: Record<ScrollAxis, string> = {
	y: "relative overflow-y-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden",
	x: "relative overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden",
};

const fadeBase =
	"pointer-events-none absolute z-10 from-[var(--scroll-fade,var(--color-surface))] opacity-0 transition-opacity duration-(--duration-default) data-[shown]:opacity-100 motion-reduce:transition-none";

const fadeEdges: Record<ScrollAxis, readonly [string, string]> = {
	y: [
		"inset-x-0 top-0 h-6 bg-linear-to-b to-transparent",
		"inset-x-0 bottom-0 h-6 bg-linear-to-t to-transparent",
	],
	x: [
		"inset-y-0 left-0 w-6 bg-linear-to-r to-transparent",
		"inset-y-0 right-0 w-6 bg-linear-to-l to-transparent",
	],
};

export interface ScrollFadesProps {
	/** The element that scrolls. */
	readonly target: RefObject<HTMLElement | null>;
	readonly axis?: ScrollAxis;
}

/**
 * The fades of a scroll area: about 24px of the surface's colour over each edge that has more beyond it. Their parent is
 * `relative` and has the scrolling element's box. A scroll listener and a `ResizeObserver` (the element and its
 * children) set them, so nothing is measured per frame and React doesn't re-render while you scroll.
 */
export function ScrollFades({ target, axis = "y" }: ScrollFadesProps) {
	const start = useRef<HTMLDivElement>(null);
	const end = useRef<HTMLDivElement>(null);
	useLayoutEffect(() => {
		const element = target.current;
		if (!element) {
			return;
		}
		const reversed = axis === "y" && getComputedStyle(element).flexDirection === "column-reverse";
		const update = () => {
			const state = fadeState(
				axis === "y"
					? {
							offset: element.scrollTop,
							viewport: element.clientHeight,
							content: element.scrollHeight,
							reversed,
						}
					: {
							offset: element.scrollLeft,
							viewport: element.clientWidth,
							content: element.scrollWidth,
						},
			);
			start.current?.toggleAttribute("data-shown", state.start);
			end.current?.toggleAttribute("data-shown", state.end);
		};
		update();
		element.addEventListener("scroll", update, { passive: true });
		if (typeof ResizeObserver === "undefined") {
			return () => element.removeEventListener("scroll", update);
		}
		const resized = new ResizeObserver(update);
		const observeAll = () => {
			resized.observe(element);
			for (const child of element.children) {
				resized.observe(child);
			}
		};
		observeAll();
		// Content that arrives later (a list that loads) is observed too.
		const added = new MutationObserver(() => {
			observeAll();
			update();
		});
		added.observe(element, { childList: true });
		return () => {
			element.removeEventListener("scroll", update);
			resized.disconnect();
			added.disconnect();
		};
	}, [target, axis]);
	const [startEdge, endEdge] = fadeEdges[axis];
	return (
		<>
			<div
				ref={start}
				aria-hidden="true"
				data-scroll-fade="start"
				className={cx(fadeBase, startEdge)}
			/>
			<div ref={end} aria-hidden="true" data-scroll-fade="end" className={cx(fadeBase, endEdge)} />
		</>
	);
}

export interface ScrollAreaProps extends Omit<ComponentProps<"div">, "ref"> {
	/**
	 * `y` (default) scrolls up and down, `x` left and right. `none` never scrolls and clips: a pane whose content scrolls
	 * itself (an open thread) in a place that scrolls for other content (the shell's page), so the same tree serves both.
	 */
	readonly axis?: ScrollAxis | "none";
	/** The surface it sits on, for the fades' colour (default: the surface around it, see `ScrollSurface`). */
	readonly surface?: ScrollSurface;
	/** The box around it: its size and place in the layout (`min-h-0 flex-1`, `max-h-64`, a border). */
	readonly className?: string;
	/** The scrolling element itself: its padding and how it lays out its content (`flex flex-col gap-2 p-4`). */
	readonly viewportClassName?: string;
	/** The scrolling element, for a caller that scrolls it itself (`FollowScroll`). */
	readonly viewportRef?: Ref<HTMLDivElement>;
	/**
	 * A pane that takes keyboard focus on its own (no focusable content to scroll by): it becomes a focusable region
	 * with this name, so `PageUp`/`PageDown` and the arrows scroll it.
	 */
	readonly label?: string;
}

function assign<T>(ref: Ref<T> | undefined, value: T | null) {
	if (typeof ref === "function") {
		ref(value);
	} else if (ref) {
		ref.current = value;
	}
}

/**
 * The one way a pane scrolls (#754, docs/design/04 §10 "Scroll area"): the platform's scroll bar is hidden, so it takes
 * no width, and fades at the edges say there is more. Wheel, trackpad, touch and keys scroll it as before. The rest of
 * the props (`onScroll`, `data-*`, `aria-*`) go to the scrolling element. Never write `overflow-auto` by hand
 * (`lint/guardrails.test.ts`).
 */
export function ScrollArea({
	axis = "y",
	surface,
	className,
	viewportClassName,
	viewportRef,
	label,
	children,
	...props
}: ScrollAreaProps) {
	const viewport = useRef<HTMLDivElement | null>(null);
	const setViewport: RefCallback<HTMLDivElement> = useCallback(
		(element) => {
			viewport.current = element;
			assign(viewportRef, element);
		},
		[viewportRef],
	);
	return (
		<div
			className={cx(
				"relative isolate flex min-h-0 min-w-0 flex-col",
				surface && scrollSurfaceClass[surface],
				className,
			)}
		>
			<div
				ref={setViewport}
				data-scroll-viewport={axis}
				{...(label ? { role: "region", "aria-label": label, tabIndex: 0 } : {})}
				className={cx(
					"min-h-0 flex-auto",
					axis === "none" ? "relative overflow-clip" : scrollViewportClass[axis],
					label &&
						"outline-none focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2",
					viewportClassName,
				)}
				{...props}
			>
				{children}
			</div>
			{axis !== "none" && <ScrollFades target={viewport} axis={axis} />}
		</div>
	);
}
