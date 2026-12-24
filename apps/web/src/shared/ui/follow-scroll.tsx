import {
	createContext,
	type ReactNode,
	useCallback,
	useEffect,
	useLayoutEffect,
	useRef,
	useState,
} from "react";
import { Button } from "./button";
import { ScrollArea } from "./scroll-area";

/** Within this many pixels of the end still counts as "at the bottom" (about a line of text). */
const NEAR_BOTTOM = 32;

/**
 * For what is inside a `FollowScroll`: stops following the newest content, because the reader opened something to read
 * (`LongContent`) and its growth must not carry them to the end. Null outside one.
 */
export const FollowScrollContext = createContext<(() => void) | null>(null);

export interface FollowScrollProps {
	/** What is shown (a thread id): a new one starts over, scrolled to the newest content once there is some. */
	readonly resetKey: string;
	/** Identifies the newest item; it changes when something arrives. Empty while nothing has loaded yet. */
	readonly tailKey: string;
	/** Changes when the person adds something themselves: always scrolls to it, wherever they were. */
	readonly ownKey: string;
	/**
	 * An element inside to open at instead of the end (`data-focus-id` is this value), e.g. the message a search found.
	 * Missing (not loaded, deleted), it opens at the end as usual.
	 */
	readonly focusId?: string;
	/** The label of the "new messages" button (already translated). */
	readonly newLabel: string;
	readonly className?: string;
	readonly children: ReactNode;
}

/**
 * A scrolling column that stays with its newest content, where a flow reads top-down (a thread). Content shorter than
 * the view stays top-aligned. A long one opens at its end and keeps following while you are at the bottom; once you
 * scroll up to read it doesn't move, and a "new messages" button brings you back. Scroll position is DOM behaviour,
 * so it lives here, like `Selectable` owns focus.
 */
export function FollowScroll({
	resetKey,
	tailKey,
	ownKey,
	focusId = "",
	newLabel,
	className,
	children,
}: FollowScrollProps) {
	const scroller = useRef<HTMLDivElement>(null);
	const content = useRef<HTMLDivElement>(null);
	const stuck = useRef(true);
	const opening = useRef(true);
	const seen = useRef({ tail: tailKey, own: ownKey });
	const focused = useRef("");
	const [unseen, setUnseen] = useState(false);

	const toBottom = () => {
		const element = scroller.current;
		if (element) {
			element.scrollTop = element.scrollHeight;
		}
		stuck.current = true;
		setUnseen(false);
	};

	const stopFollowing = useCallback(() => {
		stuck.current = false;
	}, []);

	// Scrolls to the element to focus, if it is there; reading goes on from it, so it stops following the end.
	const toFocus = (): boolean => {
		const target =
			focusId === ""
				? null
				: content.current?.querySelector(
						`[data-focus-id="${focusId.replace(/["\\]/g, (char) => `\\${char}`)}"]`,
					);
		if (!target) {
			return false;
		}
		// The pane scrolls itself: `scrollIntoView` would also move every scrollable box around it (#754).
		const pane = scroller.current;
		if (pane) {
			const offset = target.getBoundingClientRect().top - pane.getBoundingClientRect().top;
			// In the middle, but one taller than the pane from its start.
			const room = pane.clientHeight - target.getBoundingClientRect().height;
			pane.scrollTop += offset - Math.max(0, room / 2);
		}
		stuck.current = false;
		focused.current = focusId;
		return true;
	};

	// biome-ignore lint/correctness/useExhaustiveDependencies: a new thread starts over
	useLayoutEffect(() => {
		focused.current = "";
		opening.current = true;
		stuck.current = true;
		seen.current = { tail: "", own: ownKey };
		setUnseen(false);
	}, [resetKey]);

	// biome-ignore lint/correctness/useExhaustiveDependencies: reacts to what arrived, not to the helper
	useLayoutEffect(() => {
		const before = seen.current;
		seen.current = { tail: tailKey, own: ownKey };
		if (opening.current) {
			if (tailKey) {
				opening.current = false;
				if (!toFocus()) {
					toBottom();
				}
			}
			return;
		}
		if (ownKey && ownKey !== before.own) {
			toBottom();
		} else if (tailKey !== before.tail) {
			if (stuck.current) {
				toBottom();
			} else {
				setUnseen(true);
			}
		}
	}, [tailKey, ownKey]);

	// Another message to focus in a thread that is already open (a second search result of the same thread).
	// biome-ignore lint/correctness/useExhaustiveDependencies: reacts to the id, not to the helper
	useLayoutEffect(() => {
		if (focusId !== "" && focusId !== focused.current && !opening.current) {
			toFocus();
		}
	}, [focusId]);

	// Content that grows after it arrived (a code block, a card) keeps the bottom in view while you follow it.
	useEffect(() => {
		const element = content.current;
		if (!element || typeof ResizeObserver === "undefined") {
			return;
		}
		const observer = new ResizeObserver(() => {
			if (stuck.current && scroller.current) {
				scroller.current.scrollTop = scroller.current.scrollHeight;
			}
		});
		observer.observe(element);
		return () => observer.disconnect();
	}, []);

	const onScroll = () => {
		const element = scroller.current;
		if (!element) {
			return;
		}
		const atBottom = element.scrollHeight - element.scrollTop - element.clientHeight <= NEAR_BOTTOM;
		stuck.current = atBottom;
		if (atBottom) {
			setUnseen(false);
		}
	};

	return (
		<div className="relative flex min-h-0 flex-1 flex-col">
			<ScrollArea
				viewportRef={scroller}
				onScroll={onScroll}
				className="flex-1"
				{...(className ? { viewportClassName: className } : {})}
			>
				<div ref={content}>
					<FollowScrollContext value={stopFollowing}>{children}</FollowScrollContext>
				</div>
			</ScrollArea>
			{unseen && (
				<Button
					variant="secondary"
					className="-translate-x-1/2 absolute bottom-3 left-1/2 shadow-md"
					onClick={toBottom}
				>
					{newLabel}
				</Button>
			)}
		</div>
	);
}
