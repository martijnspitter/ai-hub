// OKLCH colour maths for the theme generator: conversion to sRGB, gamut fitting and WCAG 2 contrast. Pure.

export interface Oklch {
	/** Lightness, 0 (black) to 1 (white). */
	readonly l: number;
	/** Chroma: 0 is grey; sRGB tops out near 0.32. */
	readonly c: number;
	/** Hue in degrees. */
	readonly h: number;
}

type Rgb = readonly [number, number, number];

/** Linear-light sRGB of a colour (not clamped, so out-of-gamut colours show as values outside 0..1). */
export function toLinearRgb({ l, c, h }: Oklch): Rgb {
	const a = c * Math.cos((h * Math.PI) / 180);
	const b = c * Math.sin((h * Math.PI) / 180);
	const l3 = (l + 0.3963377774 * a + 0.2158037573 * b) ** 3;
	const m3 = (l - 0.1055613458 * a - 0.0638541728 * b) ** 3;
	const s3 = (l - 0.0894841775 * a - 1.291485548 * b) ** 3;
	return [
		4.0767416621 * l3 - 3.3077115913 * m3 + 0.2309699292 * s3,
		-1.2684380046 * l3 + 2.6097574011 * m3 - 0.3413193965 * s3,
		-0.0041960863 * l3 - 0.7034186147 * m3 + 1.707614701 * s3,
	];
}

const epsilon = 1e-4;

export function inGamut(value: Oklch): boolean {
	return toLinearRgb(value).every((channel) => channel >= -epsilon && channel <= 1 + epsilon);
}

const roundTo = (value: number, digits: number) => Number(value.toFixed(digits));

/**
 * A colour as written in CSS (lightness and chroma to 3 digits, hue to 1) with its chroma reduced until it is inside
 * sRGB. Contrast is computed on exactly this value, so what the generator checks is what the browser draws.
 */
export function color(l: number, c: number, h: number): Oklch {
	const lightness = roundTo(Math.min(1, Math.max(0, l)), 3);
	const hue = roundTo(((h % 360) + 360) % 360, 1);
	if (lightness <= 0 || lightness >= 1) {
		return { l: lightness, c: 0, h: hue };
	}
	let chroma = roundTo(Math.max(0, c), 3);
	while (chroma > 0 && !inGamut({ l: lightness, c: chroma, h: hue })) {
		chroma = roundTo(chroma - 0.001, 3);
	}
	return { l: lightness, c: chroma, h: hue };
}

/** WCAG 2 relative luminance. */
export function relativeLuminance(value: Oklch): number {
	const [r, g, b] = toLinearRgb(value).map((channel) => Math.min(1, Math.max(0, channel))) as [
		number,
		number,
		number,
	];
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** WCAG 2 contrast ratio, 1 to 21. */
export function contrastRatio(a: Oklch, b: Oklch): number {
	const [light, dark] = [relativeLuminance(a), relativeLuminance(b)].sort((x, y) => y - x) as [
		number,
		number,
	];
	return (light + 0.05) / (dark + 0.05);
}

/** The lowest contrast of `value` against any of `backgrounds`. */
export function minContrast(value: Oklch, backgrounds: readonly Oklch[]): number {
	return Math.min(...backgrounds.map((background) => contrastRatio(value, background)));
}

/** `oklch(0.975 0.004 250)`. */
export function formatOklch({ l, c, h }: Oklch): string {
	return `oklch(${l} ${c} ${h})`;
}

/** Reads what `formatOklch` writes; throws on anything else. */
export function parseOklch(css: string): Oklch {
	const match = /^oklch\(([\d.]+) ([\d.]+) ([\d.]+)\)$/.exec(css.trim());
	if (!match) {
		throw new Error(`not a plain oklch() colour: ${css}`);
	}
	return { l: Number(match[1]), c: Number(match[2]), h: Number(match[3]) };
}
