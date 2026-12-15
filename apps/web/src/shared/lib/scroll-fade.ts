/**
 * Where a scroll area's fades show (#754): a fade at the start while there is more before what is on screen, at the end
 * while there is more after it, none at the ends and none when nothing scrolls. Pure, so `ScrollArea` only measures.
 */

/** One axis of a scrolling element: `scrollTop`/`scrollLeft`, `clientHeight`/`clientWidth`, `scrollHeight`/`scrollWidth`. */
export interface ScrollMetrics {
	readonly offset: number;
	readonly viewport: number;
	readonly content: number;
	/**
	 * A reversed flow (`flex-direction: column-reverse`, a chat that keeps its newest message in view): the browser
	 * puts offset 0 at the end and counts negative towards the start.
	 */
	readonly reversed?: boolean;
}

export interface FadeState {
	/** More content before what is shown (above, or left): fade the start edge. */
	readonly start: boolean;
	/** More content after what is shown (below, or right): fade the end edge. */
	readonly end: boolean;
}

/** Within this of an end still counts as the end: scroll positions are fractional on zoomed and high-density screens. */
const EDGE = 1;

export function fadeState({
	offset,
	viewport,
	content,
	reversed = false,
}: ScrollMetrics): FadeState {
	const range = content - viewport;
	if (range <= EDGE) {
		return { start: false, end: false };
	}
	const fromStart = Math.min(range, Math.max(0, reversed ? offset + range : offset));
	return { start: fromStart > EDGE, end: range - fromStart > EDGE };
}
