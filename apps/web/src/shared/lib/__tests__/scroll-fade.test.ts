import { describe, expect, it } from "vitest";
import { fadeState } from "../scroll-fade";

const area = { viewport: 300, content: 1000 };

describe("fadeState", () => {
	it("shows no fade when nothing scrolls", () => {
		expect(fadeState({ offset: 0, viewport: 300, content: 300 })).toEqual({
			start: false,
			end: false,
		});
		expect(fadeState({ offset: 0, viewport: 300, content: 120 })).toEqual({
			start: false,
			end: false,
		});
	});

	it("at the top, only the end fades: there is more below", () => {
		expect(fadeState({ ...area, offset: 0 })).toEqual({ start: false, end: true });
	});

	it("in the middle, both ends fade", () => {
		expect(fadeState({ ...area, offset: 350 })).toEqual({ start: true, end: true });
	});

	it("at the end, only the start fades: there is more above", () => {
		expect(fadeState({ ...area, offset: 700 })).toEqual({ start: true, end: false });
	});

	it("counts a pixel from either end as the end (fractional scroll positions on zoomed or high-density screens)", () => {
		expect(fadeState({ ...area, offset: 0.6 })).toEqual({ start: false, end: true });
		expect(fadeState({ ...area, offset: 699.4 })).toEqual({ start: true, end: false });
	});

	it("ignores an overscroll bounce past either end", () => {
		expect(fadeState({ ...area, offset: -40 })).toEqual({ start: false, end: true });
		expect(fadeState({ ...area, offset: 760 })).toEqual({ start: true, end: false });
	});

	it("reads a reversed column (newest at the bottom, scrollTop 0 there and negative above) the same way", () => {
		expect(fadeState({ ...area, offset: 0, reversed: true })).toEqual({ start: true, end: false });
		expect(fadeState({ ...area, offset: -350, reversed: true })).toEqual({
			start: true,
			end: true,
		});
		expect(fadeState({ ...area, offset: -700, reversed: true })).toEqual({
			start: false,
			end: true,
		});
	});
});
