// Whether the viewport is narrow (a phone), reported into the store. Only this adapter listens to the viewport's
// size (ADR-0018); layout itself is CSS, this only tells the use cases what the CSS is doing.
import type { UnknownAction } from "@reduxjs/toolkit";
import {
	narrowBreakpoint,
	panelWideChanged,
	viewportChanged,
	wideBreakpoint,
} from "../store/layout.slice";

/** The media query that is true below the breakpoint. */
export const narrowQuery = `(max-width: ${narrowBreakpoint - 0.02}px)`;

/** The part of `matchMedia` the adapter uses. */
export interface NarrowMedia {
	readonly matches: boolean;
	/** Calls back when `matches` may have changed; returns how to stop. */
	onChange(callback: () => void): () => void;
}

function browserMedia(query: string): NarrowMedia {
	const list = window.matchMedia(query);
	return {
		get matches() {
			return list.matches;
		},
		onChange(callback) {
			list.addEventListener("change", callback);
			return () => list.removeEventListener("change", callback);
		},
	};
}

/** Reports whether the viewport is narrow now and whenever that changes. Returns how to stop. */
export function startViewportAdapter(
	dispatch: (action: UnknownAction) => void,
	media: NarrowMedia = browserMedia(narrowQuery),
): () => void {
	let last: boolean | null = null;
	const report = () => {
		if (media.matches !== last) {
			last = media.matches;
			dispatch(viewportChanged({ narrow: media.matches }));
		}
	};
	report();
	return media.onChange(report);
}

/** The media query that is true from the wide breakpoint up. */
export const wideQuery = `(min-width: ${wideBreakpoint}px)`;

/** Reports whether the viewport is wide enough for a side panel beside the page, now and whenever that changes. */
export function startWideViewportAdapter(
	dispatch: (action: UnknownAction) => void,
	media: NarrowMedia = browserMedia(wideQuery),
): () => void {
	let last: boolean | null = null;
	const report = () => {
		if (media.matches !== last) {
			last = media.matches;
			dispatch(panelWideChanged(media.matches));
		}
	};
	report();
	return media.onChange(report);
}

/** The part of `window.visualViewport` the adapter uses. */
export interface VisibleViewport {
	readonly height: number;
	/** Calls back when the visible area changes (the on-screen keyboard opens or closes); returns how to stop. */
	onResize(callback: () => void): () => void;
}

function browserVisibleViewport(): VisibleViewport | null {
	const viewport = window.visualViewport;
	if (!viewport) {
		return null;
	}
	return {
		get height() {
			return viewport.height;
		},
		onResize(callback) {
			viewport.addEventListener("resize", callback);
			return () => viewport.removeEventListener("resize", callback);
		},
	};
}

/**
 * Keeps `--app-height` on `root` at the height of what is visible, so the shell (and the composer at its bottom) ends
 * above the on-screen keyboard (`dvh` alone doesn't shrink for it on every browser). Returns how to stop.
 */
export function startVisibleHeightAdapter(
	root: { setProperty(name: string, value: string): void; removeProperty(name: string): void },
	viewport: VisibleViewport | null = browserVisibleViewport(),
): () => void {
	if (!viewport) {
		return () => undefined;
	}
	const report = () => root.setProperty("--app-height", `${Math.round(viewport.height)}px`);
	report();
	const stop = viewport.onResize(report);
	return () => {
		stop();
		root.removeProperty("--app-height");
	};
}
