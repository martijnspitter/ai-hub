import {
	type ReactNode,
	use,
	useCallback,
	useEffect,
	useId,
	useLayoutEffect,
	useRef,
	useState,
} from "react";
import { FollowScrollContext } from "./follow-scroll";

/** Content taller than this folds, in rem (about one and a half laptop screens). */
const FOLD_AFTER = 75;

export interface LongContentLabels {
	readonly showMore: string;
	readonly showLess: string;
}

/** `none`: short enough to show whole. */
type Fold = "none" | "folded" | "open";

/**
 * Content that folds when it is very tall (#886): its first 40rem, fading out, and a button that shows the rest.
 * Whatever scrolls the hidden part into view (the keyboard's focus, the browser's find) opens it too. What you were
 * reading stays where it is on screen when it opens, and folding it again brings its start back into view.
 */
export function LongContent({
	labels,
	children,
}: {
	readonly labels: LongContentLabels;
	readonly children: ReactNode;
}) {
	const id = useId();
	const root = useRef<HTMLDivElement>(null);
	const clip = useRef<HTMLDivElement>(null);
	const content = useRef<HTMLDivElement>(null);
	const [fold, setFold] = useState<Fold>("none");
	const current = useRef<Fold>("none");
	/** Someone used what is inside (opened a code block, say): it doesn't fold under their hands when that makes it taller. */
	const used = useRef(false);
	const stopFollowing = use(FollowScrollContext);

	// The attribute is set at once, not only when React renders it: a scroll area around it places itself in the same
	// layout pass (`FollowScroll` opening at a message), and has to see the folded height.
	const change = useCallback((next: Fold) => {
		if (next !== current.current) {
			current.current = next;
			root.current?.setAttribute("data-fold", next);
			setFold(next);
		}
	}, []);

	useLayoutEffect(() => {
		const element = content.current;
		if (!element) {
			return;
		}
		const measure = () => {
			const rem = Number.parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
			const tall = element.offsetHeight > FOLD_AFTER * rem;
			if (!tall) {
				change("none");
			} else if (current.current === "none") {
				change(used.current ? "open" : "folded");
			}
		};
		measure();
		if (typeof ResizeObserver === "undefined") {
			return;
		}
		// A diagram or a code block can grow after it is drawn, and a narrower column is a taller text.
		const observer = new ResizeObserver(measure);
		observer.observe(element);
		return () => observer.disconnect();
	}, [change]);

	/** Changes the fold, and scrolls so that this content's top ends up where `top` says (from the scroll area's own top). */
	const changeAt = (next: Fold, top: (now: number) => number) => {
		const box = root.current;
		const pane = box?.closest<HTMLElement>('[data-scroll-viewport="y"]');
		if (!box || !pane) {
			change(next);
			return;
		}
		const topOf = () => box.getBoundingClientRect().top - pane.getBoundingClientRect().top;
		const wanted = top(topOf());
		stopFollowing?.();
		change(next);
		pane.scrollTop += topOf() - wanted;
	};

	const toggle = () =>
		fold === "folded"
			? changeAt("open", (now) => now)
			: changeAt("folded", (now) => Math.max(now, 0));

	// The clipped box has no scroll bar, but focus and find scroll it all the same to show what they found.
	const onScroll = () => {
		const scrolled = clip.current?.scrollTop ?? 0;
		if (current.current === "folded" && scrolled > 0) {
			changeAt("open", (now) => now - scrolled);
		}
	};

	// A press inside counts as using it. The listener is on the DOM node: the content is not itself a control.
	useEffect(() => {
		const element = content.current;
		const onClick = () => {
			used.current = true;
		};
		element?.addEventListener("click", onClick, true);
		return () => element?.removeEventListener("click", onClick, true);
	}, []);

	return (
		<div ref={root} data-fold={fold} className="group/fold flex min-w-0 flex-col items-start gap-1">
			<div
				ref={clip}
				id={id}
				onScroll={onScroll}
				className="w-full min-w-0 group-data-[fold=folded]/fold:max-h-160 group-data-[fold=folded]/fold:overflow-hidden group-data-[fold=folded]/fold:[mask-image:linear-gradient(to_bottom,black_calc(100%-6rem),transparent)]"
			>
				<div ref={content} className="flow-root">
					{children}
				</div>
			</div>
			<button
				type="button"
				aria-expanded={fold === "open"}
				aria-controls={id}
				onClick={toggle}
				className="rounded-control py-1 font-medium text-accent-strong text-sm hover:underline focus-visible:outline-2 focus-visible:outline-focus group-data-[fold=none]/fold:hidden max-md:min-h-11"
			>
				{fold === "open" ? labels.showLess : labels.showMore}
			</button>
		</div>
	);
}
