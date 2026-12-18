import { describe, expect, it } from "vitest";
import { contrastRatio, inGamut, minContrast } from "../oklch";
import { type ColorRole, colorRoles, generateTheme, type ThemeInputs } from "../theme-generator";
import {
	cssNameOf,
	flattenTokens,
	generateThemes,
	generateTokensCss,
	themeIds,
	themeInputs,
} from "../tokens";
import tokensJson from "../tokens.json";

const themes = generateThemes();

/** Text pairs: a role drawn as text, and the roles it can sit on. WCAG AA: 4.5:1. */
function textPairs(theme: ReturnType<typeof generateTheme>) {
	const c = theme.colors;
	const surfaces: ColorRole[] = [
		"surface",
		"canvas",
		"panel",
		"surface-sunken",
		"surface-person",
		"hover",
		"selected",
	];
	const code: ColorRole[] = [
		"surface-sunken",
		"surface",
		"canvas",
		"panel",
		"diff-added",
		"diff-removed",
	];
	const pair = (fg: ColorRole, bgs: ColorRole[]) =>
		bgs.map((bg) => ({ name: `${fg} on ${bg}`, ratio: contrastRatio(c[fg], c[bg]) }));
	return [
		...pair("ink", surfaces),
		...pair("ink-muted", surfaces),
		...pair("ink", ["accent-soft"]),
		...pair("ink-muted", ["accent-soft"]),
		...pair("accent-strong", [...surfaces, "accent-soft"]),
		...pair("accent", ["surface", "canvas", "panel", "surface-sunken", "surface-person"]),
		...pair("accent-ink", ["accent", "accent-strong"]),
		...pair("success", [...surfaces, "success-soft"]),
		...pair("warning", [...surfaces, "warning-soft"]),
		...pair("danger", [...surfaces, "danger-soft"]),
		...pair("unit-ink", [
			"unit-1",
			"unit-2",
			"unit-3",
			"unit-4",
			"unit-5",
			"unit-6",
			"unit-7",
			"unit-8",
		]),
		...pair("diff-added-ink", [...surfaces, "diff-added", "diff-added-gutter"]),
		...pair("diff-removed-ink", [...surfaces, "diff-removed", "diff-removed-gutter"]),
		...pair("diff-number", [
			"surface-sunken",
			"surface",
			"panel",
			"diff-added-gutter",
			"diff-removed-gutter",
		]),
		...pair("code-foreground", code),
		...pair("code-token-comment", code),
		...pair("code-token-constant", code),
		...pair("code-token-function", code),
		...pair("code-token-keyword", code),
		...pair("code-token-link", code),
		...pair("code-token-parameter", code),
		...pair("code-token-string", code),
		...pair("code-token-string-expression", code),
	];
}

describe("generated themes", () => {
	for (const id of themeIds) {
		const theme = themes[id];

		it(`${id}: every text pair meets WCAG AA (4.5:1)`, () => {
			for (const { name, ratio } of textPairs(theme)) {
				expect(ratio, `${id}: ${name}`).toBeGreaterThanOrEqual(4.5);
			}
		});

		it(`${id}: focus, unit colours and borders meet the 3:1 non-text contrast`, () => {
			const c = theme.colors;
			const page = [c.surface, c.canvas];
			expect(
				minContrast(c.focus, [...page, c["surface-sunken"], c.selected]),
			).toBeGreaterThanOrEqual(3);
			for (let unit = 1; unit <= 8; unit++) {
				expect(
					minContrast(c[`unit-${unit}` as ColorRole], page),
					`unit-${unit}`,
				).toBeGreaterThanOrEqual(3);
			}
			if (id === "high-contrast") {
				expect(minContrast(c.line, [c.surface, c.canvas, c.panel])).toBeGreaterThanOrEqual(3);
			}
		});

		it(`${id}: every colour is inside sRGB and every role is set`, () => {
			for (const role of colorRoles) {
				expect(inGamut(theme.colors[role]), `${id}: ${role}`).toBe(true);
			}
		});
	}

	for (const id of themeIds) {
		it(`${id}: body, muted and accent text hold AA (4.5:1) on surface-person (#398)`, () => {
			const { colors } = themes[id];
			for (const fg of ["ink", "ink-muted", "accent", "accent-strong"] as const) {
				expect(
					contrastRatio(colors[fg], colors["surface-person"]),
					`${id}: ${fg} on surface-person`,
				).toBeGreaterThanOrEqual(4.5);
			}
		});
	}

	it("surface-person is a faint tint: visible against the page, never a boundary", () => {
		for (const id of themeIds) {
			const { colors } = themes[id];
			const ratio = contrastRatio(colors["surface-person"], colors.surface);
			expect(ratio, id).toBeGreaterThan(1.03);
			expect(ratio, id).toBeLessThan(1.3);
		}
	});

	it("high contrast beats the standard themes on the muted text", () => {
		const ratio = (id: (typeof themeIds)[number]) =>
			contrastRatio(themes[id].colors["ink-muted"], themes[id].colors.surface);
		expect(ratio("high-contrast")).toBeGreaterThan(ratio("dark"));
	});

	it("dark themes put the surface above the canvas, light themes the reverse", () => {
		expect(themes.dark.colors.surface.l).toBeGreaterThan(themes.dark.colors.canvas.l);
		expect(themes.light.colors.surface.l).toBeGreaterThan(themes.light.colors.canvas.l);
		expect(themes.light.colors.ink.l).toBeLessThan(themes.light.colors.surface.l);
		expect(themes.dark.colors.ink.l).toBeGreaterThan(themes.dark.colors.surface.l);
	});

	it("holds AA for any base, accent and contrast, not just ours", () => {
		const bases = [
			{ hue: 0, chroma: 0 },
			{ hue: 90, chroma: 0.02 },
			{ hue: 200, chroma: 0.03 },
			{ hue: 330, chroma: 0.015 },
		];
		const accents = [
			{ l: 0.45, c: 0.2, h: 30 },
			{ l: 0.7, c: 0.12, h: 100 },
			{ l: 0.6, c: 0.15, h: 160 },
			{ l: 0.85, c: 0.1, h: 210 },
			{ l: 0.3, c: 0.1, h: 280 },
		];
		for (const base of bases) {
			for (const accent of accents) {
				for (const contrast of [0, 0.5, 1]) {
					for (const mode of ["light", "dark"] as const) {
						const inputs: ThemeInputs = { mode, contrast, base, accent };
						for (const { name, ratio } of textPairs(generateTheme(inputs))) {
							expect(ratio, `${JSON.stringify(inputs)}: ${name}`).toBeGreaterThanOrEqual(4.5);
						}
					}
				}
			}
		}
	}, 60_000);
});

describe("tokens.json", () => {
	const tokens = flattenTokens(tokensJson as never);

	it("reads the three inputs of every theme", () => {
		const inputs = themeInputs();
		expect(inputs.light.mode).toBe("light");
		expect(inputs["high-contrast"].contrast).toBe(1);
		expect(inputs.dark.accent).toEqual(inputs.light.accent);
	});

	it("gives each CSS-facing token a name, and resolves every reference", () => {
		const css = generateTokensCss();
		expect(css).toContain("--radius-control: var(--radius-md);");
		expect(css).toContain("--color-sidebar: var(--color-canvas);");
		expect(css).toContain('--font-sans: "Inter Variable", ui-sans-serif');
		expect(css).toContain("--ease-standard: cubic-bezier(0.2, 0, 0, 1);");
		expect(css).toContain(':root[data-theme="high-contrast"]');
		expect(css).toContain("@media (prefers-color-scheme: dark)");
		expect(css).toContain("@media (prefers-contrast: more)");
		expect(tokens.length).toBeGreaterThan(20);
		expect(cssNameOf("primitive.color.base")).toBeNull();
	});
});
