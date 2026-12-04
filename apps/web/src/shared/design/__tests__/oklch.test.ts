import { describe, expect, it } from "vitest";
import {
	color,
	contrastRatio,
	formatOklch,
	inGamut,
	parseOklch,
	relativeLuminance,
} from "../oklch";

describe("oklch", () => {
	it("knows white and black: luminance 1 and 0, contrast 21:1", () => {
		const white = color(1, 0, 0);
		const black = color(0, 0, 0);
		expect(relativeLuminance(white)).toBeCloseTo(1, 3);
		expect(relativeLuminance(black)).toBeCloseTo(0, 3);
		expect(contrastRatio(white, black)).toBeCloseTo(21, 0);
		expect(contrastRatio(black, white)).toBeCloseTo(21, 0);
	});

	it("matches a known pair: #767676 on white is 4.54:1 (the AA grey)", () => {
		// #767676 has linear luminance 0.1812, so OKLCH lightness 0.1812^(1/3).
		const grey = { l: 0.566, c: 0, h: 0 };
		expect(contrastRatio(grey, color(1, 0, 0))).toBeCloseTo(4.54, 1);
	});

	it("reduces the chroma of a colour outside sRGB until it fits, keeping lightness and hue", () => {
		const vivid = color(0.5, 0.4, 25);
		expect(inGamut(vivid)).toBe(true);
		expect(vivid.c).toBeLessThan(0.4);
		expect(vivid.l).toBe(0.5);
		expect(vivid.h).toBe(25);
	});

	it("round-trips through CSS", () => {
		const value = color(0.52, 0.15, 185);
		expect(parseOklch(formatOklch(value))).toEqual(value);
		expect(() => parseOklch("#fff")).toThrow();
	});
});
