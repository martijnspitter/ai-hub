import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { panelWideChanged, viewportChanged } from "@/core/store/layout.slice";
import {
	type NarrowMedia,
	narrowQuery,
	startViewportAdapter,
	startVisibleHeightAdapter,
	startWideViewportAdapter,
	type VisibleViewport,
	wideQuery,
} from "../viewport.adapter";

function fakeMedia(matches: boolean) {
	const state = { matches, callbacks: new Set<() => void>() };
	const media: NarrowMedia = {
		get matches() {
			return state.matches;
		},
		onChange(callback) {
			state.callbacks.add(callback);
			return () => state.callbacks.delete(callback);
		},
	};
	const set = (next: boolean) => {
		state.matches = next;
		for (const callback of state.callbacks) {
			callback();
		}
	};
	return { media, set };
}

describe("startViewportAdapter", () => {
	it("reports the state now and each crossing of the breakpoint, until stopped", () => {
		const { media, set } = fakeMedia(true);
		const dispatched: UnknownAction[] = [];

		const stop = startViewportAdapter((action) => dispatched.push(action), media);
		set(true); // no change
		set(false);
		stop();
		set(true);

		expect(dispatched).toEqual([
			viewportChanged({ narrow: true }),
			viewportChanged({ narrow: false }),
		]);
	});
	it("reports whether a side panel fits beside the page, until stopped", () => {
		const { media, set } = fakeMedia(false);
		const dispatched: UnknownAction[] = [];

		const stop = startWideViewportAdapter((action) => dispatched.push(action), media);
		set(true);
		stop();
		set(false);

		expect(dispatched).toEqual([panelWideChanged(false), panelWideChanged(true)]);
	});
	it("asks for widths from 1280px up for the side panel", () => {
		expect(wideQuery).toBe("(min-width: 1280px)");
	});
	it("asks for widths below 768px", () => {
		expect(narrowQuery).toBe("(max-width: 767.98px)");
	});
});

describe("startVisibleHeightAdapter", () => {
	it("keeps --app-height at the visible height until stopped", () => {
		const style = new Map<string, string>();
		const callbacks = new Set<() => void>();
		const viewport = {
			height: 844,
			onResize(callback: () => void) {
				callbacks.add(callback);
				return () => callbacks.delete(callback);
			},
		} satisfies VisibleViewport & { height: number };
		const root = {
			setProperty: (name: string, value: string) => style.set(name, value),
			removeProperty: (name: string) => style.delete(name),
		};

		const stop = startVisibleHeightAdapter(root, viewport);
		expect(style.get("--app-height")).toBe("844px");
		viewport.height = 508.4; // the keyboard opened
		for (const callback of callbacks) {
			callback();
		}
		expect(style.get("--app-height")).toBe("508px");
		stop();
		expect(style.has("--app-height")).toBe(false);
	});
	it("does nothing without a visual viewport", () => {
		expect(() =>
			startVisibleHeightAdapter({ setProperty() {}, removeProperty() {} }, null)(),
		).not.toThrow();
	});
});
