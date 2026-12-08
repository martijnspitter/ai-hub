import { describe, expect, it } from "vitest";
import {
	actualBox,
	fitBox,
	panBy,
	resizeBox,
	scaleOf,
	viewBoxAttribute,
	wheelFactor,
	zoomAt,
	zoomPercent,
	zoomToCenter,
} from "../pan-zoom";

const home = { x: 0, y: 0, width: 2000, height: 1000 };
const screen = { width: 1000, height: 800 };

describe("fitBox", () => {
	it("shows the whole drawing, centred, in the screen's proportions", () => {
		// 1000 / 2000 = 0.5 px per unit: the drawing is 500px high on an 800px screen.
		expect(fitBox(home, screen)).toEqual({ x: 0, y: -300, width: 2000, height: 1600 });
	});

	it("fits a tall drawing by its height", () => {
		expect(fitBox({ x: 10, y: 20, width: 100, height: 800 }, screen)).toEqual({
			x: 10 + 50 - 500,
			y: 20,
			width: 1000,
			height: 800,
		});
	});
});

describe("scale and percentage", () => {
	it("is the screen pixels per drawing unit; 100% is actual size", () => {
		expect(scaleOf(fitBox(home, screen), screen)).toBe(0.5);
		expect(zoomPercent(0.5)).toBe(50);
		expect(zoomPercent(1.004)).toBe(100);
		expect(zoomPercent(8)).toBe(800);
	});
});

describe("actualBox", () => {
	it("is one pixel per unit around the same centre", () => {
		const box = actualBox(fitBox(home, screen), screen);
		expect(box).toEqual({ x: 500, y: 100, width: 1000, height: 800 });
		expect(scaleOf(box, screen)).toBe(1);
	});
});

describe("zoomAt", () => {
	const start = fitBox(home, screen);

	it("keeps the point under the pointer still", () => {
		const point = { x: 250, y: 400 };
		const before = { x: start.x + point.x / 0.5, y: start.y + point.y / 0.5 };
		const next = zoomAt(start, screen, home, 2, point);
		expect(scaleOf(next, screen)).toBe(1);
		const after = { x: next.x + point.x / 1, y: next.y + point.y / 1 };
		expect(after).toEqual(before);
	});

	it("zooms out of the limit no further than fit", () => {
		expect(zoomAt(start, screen, home, 0.1, { x: 500, y: 400 })).toEqual(start);
	});

	it("zooms in no further than 800%", () => {
		const big = zoomAt(start, screen, home, 1000, { x: 500, y: 400 });
		expect(scaleOf(big, screen)).toBe(8);
	});

	it("lets a small drawing grow past 800% only as far as fit", () => {
		const small = { x: 0, y: 0, width: 50, height: 40 };
		const fit = fitBox(small, screen);
		expect(scaleOf(fit, screen)).toBe(20);
		expect(zoomAt(fit, screen, small, 2, { x: 0, y: 0 })).toEqual(fit);
	});

	it("lets a small drawing go down to actual size", () => {
		const small = { x: 0, y: 0, width: 400, height: 300 };
		const fit = fitBox(small, screen);
		expect(scaleOf(fit, screen)).toBe(2.5);
		expect(scaleOf(zoomAt(fit, screen, small, 0.01, { x: 500, y: 400 }), screen)).toBe(1);
	});
});

describe("zoomToCenter", () => {
	it("zooms around the middle of the screen", () => {
		const start = fitBox(home, screen);
		const next = zoomToCenter(start, screen, home, 2);
		expect(next.x + next.width / 2).toBe(start.x + start.width / 2);
		expect(next.y + next.height / 2).toBe(start.y + start.height / 2);
		expect(scaleOf(next, screen)).toBe(1);
	});
});

describe("panBy", () => {
	const zoomed = actualBox(fitBox(home, screen), screen);

	it("moves the drawing with the pointer: dragging right shows what is to the left", () => {
		expect(panBy(zoomed, screen, home, 100, 50)).toEqual({
			...zoomed,
			x: zoomed.x - 100,
			y: zoomed.y - 50,
		});
	});

	it("moves by drawing units, so a zoomed-in drag is slower", () => {
		const closer = zoomAt(zoomed, screen, home, 2, { x: 500, y: 400 });
		expect(panBy(closer, screen, home, 100, 0).x).toBe(closer.x - 50);
	});

	it("never takes the drawing's whole area off the screen: the view's centre stays within it", () => {
		const far = panBy(zoomed, screen, home, -100000, -100000);
		expect(far.x + far.width / 2).toBe(2000);
		expect(far.y + far.height / 2).toBe(1000);
		const other = panBy(zoomed, screen, home, 100000, 100000);
		expect(other.x + other.width / 2).toBe(0);
		expect(other.y + other.height / 2).toBe(0);
	});
});

describe("wheelFactor", () => {
	it("zooms in when the wheel goes up and out when it goes down, symmetrically", () => {
		expect(wheelFactor(-100, 0, false)).toBeGreaterThan(1);
		expect(wheelFactor(100, 0, false)).toBeLessThan(1);
		expect(wheelFactor(-100, 0, false) * wheelFactor(100, 0, false)).toBeCloseTo(1);
	});

	it("counts a trackpad pinch (ctrl) and a line-based wheel as bigger steps", () => {
		expect(wheelFactor(-10, 0, true)).toBeGreaterThan(wheelFactor(-10, 0, false));
		expect(wheelFactor(-3, 1, false)).toBeGreaterThan(wheelFactor(-3, 0, false));
	});
});

describe("viewBoxAttribute", () => {
	it("writes the four numbers", () => {
		expect(viewBoxAttribute({ x: 1.5, y: -2, width: 300, height: 200 })).toBe("1.5 -2 300 200");
	});
});

describe("resizeBox", () => {
	it("keeps the centre and the scale when the screen changes size", () => {
		const start = actualBox(fitBox(home, screen), screen);
		const next = resizeBox(start, screen, { width: 500, height: 400 });
		expect(next).toEqual({ x: 750, y: 300, width: 500, height: 400 });
		expect(scaleOf(next, { width: 500, height: 400 })).toBe(1);
	});
});
