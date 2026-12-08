// Zoom and pan of a drawing by changing its SVG `viewBox` (#551): pure math, no DOM. A "box" is the part of the
// drawing the screen shows, in the drawing's own units; the screen is `Size` pixels. The box always has the screen's
// proportions, so one scale (screen pixels per unit) describes it. 100% is actual size: one pixel per unit.

export interface Box {
	readonly x: number;
	readonly y: number;
	readonly width: number;
	readonly height: number;
}

export interface Size {
	readonly width: number;
	readonly height: number;
}

/** A point on the screen, in pixels from its top-left corner. */
export interface Point {
	readonly x: number;
	readonly y: number;
}

/** The most the drawing is shown enlarged: 800%. */
const maxScale = 8;

/** One step of the `+` and `-` keys and buttons. */
export const zoomStep = 1.25;

/** Pixels per drawing unit. */
export function scaleOf(box: Box, screen: Size): number {
	return screen.width / box.width;
}

/** The scale of `box` as a whole percentage ("100" is actual size). */
export function zoomPercent(scale: number): number {
	return Math.round(scale * 100);
}

/** The scale that shows the whole `home` on the screen. */
function fitScale(home: Box, screen: Size): number {
	return Math.min(screen.width / home.width, screen.height / home.height);
}

/** From fit (or actual size when the drawing is small enough to be bigger than that) to 800%. */
function limits(home: Box, screen: Size): { min: number; max: number } {
	const fit = fitScale(home, screen);
	return { min: Math.min(fit, 1), max: Math.max(maxScale, fit) };
}

/** The box of `scale` around `centre`. */
function boxAround(centre: Point, scale: number, screen: Size): Box {
	const width = screen.width / scale;
	const height = screen.height / scale;
	return { x: centre.x - width / 2, y: centre.y - height / 2, width, height };
}

/** The same view (centre and scale) on a screen of another size: the window was resized. */
export function resizeBox(box: Box, from: Size, to: Size): Box {
	return boxAround({ x: box.x + box.width / 2, y: box.y + box.height / 2 }, scaleOf(box, from), to);
}

/** The whole drawing, centred, as large as the screen allows. */
export function fitBox(home: Box, screen: Size): Box {
	return boxAround(
		{ x: home.x + home.width / 2, y: home.y + home.height / 2 },
		fitScale(home, screen),
		screen,
	);
}

/** One pixel per unit, around the same centre. */
export function actualBox(box: Box, screen: Size): Box {
	return boxAround({ x: box.x + box.width / 2, y: box.y + box.height / 2 }, 1, screen);
}

/** Keeps the box's centre inside the drawing: it can be moved around, never off the screen entirely. */
function keepNear(box: Box, home: Box): Box {
	const centreX = Math.min(Math.max(box.x + box.width / 2, home.x), home.x + home.width);
	const centreY = Math.min(Math.max(box.y + box.height / 2, home.y), home.y + home.height);
	return { ...box, x: centreX - box.width / 2, y: centreY - box.height / 2 };
}

/** Zooms by `factor` (above 1 closer) and keeps the drawing under `point` where it is. Within the limits. */
export function zoomAt(box: Box, screen: Size, home: Box, factor: number, point: Point): Box {
	const { min, max } = limits(home, screen);
	const before = scaleOf(box, screen);
	const after = Math.min(Math.max(before * factor, min), max);
	if (after === before) {
		return box;
	}
	const under = { x: box.x + point.x / before, y: box.y + point.y / before };
	return keepNear(
		{
			x: under.x - point.x / after,
			y: under.y - point.y / after,
			width: screen.width / after,
			height: screen.height / after,
		},
		home,
	);
}

/** Zooms around the middle of the screen (the buttons and keys). */
export function zoomToCenter(box: Box, screen: Size, home: Box, factor: number): Box {
	return zoomAt(box, screen, home, factor, { x: screen.width / 2, y: screen.height / 2 });
}

/** Moves the drawing by `dx`, `dy` screen pixels (a drag): the drawing follows the pointer. */
export function panBy(box: Box, screen: Size, home: Box, dx: number, dy: number): Box {
	const scale = scaleOf(box, screen);
	return keepNear({ ...box, x: box.x - dx / scale, y: box.y - dy / scale }, home);
}

/** How much one wheel event zooms: a trackpad pinch (`ctrlKey`) is finer-grained than a wheel, lines count as pixels × 16. */
export function wheelFactor(deltaY: number, deltaMode: number, ctrlKey: boolean): number {
	const pixels = deltaMode === 1 ? deltaY * 16 : deltaY;
	return Math.exp(-pixels * (ctrlKey ? 0.01 : 0.002));
}

/** The `viewBox` attribute of a box. */
export function viewBoxAttribute(box: Box): string {
	return `${box.x} ${box.y} ${box.width} ${box.height}`;
}
