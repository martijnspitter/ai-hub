// The theme generator (ADR-0033): one light, dark or high-contrast theme from three inputs, in OKLCH like Linear's.
//   base     the hue and chroma that tints every neutral (canvas, surfaces, lines, text)
//   accent   the one colour used for state and focus
//   contrast 0 (soft) .. 1 (maximum): spreads the surface ladder and raises every contrast target
// Every pair a component draws (text on a surface, accent text, status text on its tint, unit colours, code tokens)
// is solved against the surfaces it can sit on, so WCAG AA holds by construction for every input, not by luck.
import { color, minContrast, type Oklch } from "./oklch";

type ThemeMode = "light" | "dark";

export interface ThemeInputs {
	readonly mode: ThemeMode;
	/** 0 soft, 0.5 standard, 1 maximum. */
	readonly contrast: number;
	readonly base: { readonly hue: number; readonly chroma: number };
	readonly accent: Oklch;
}

/** Semantic colour roles, in the order they are written. A role `x` is the CSS variable `--color-x`. */
export const colorRoles = [
	"canvas",
	"surface",
	"panel",
	"surface-sunken",
	"surface-person",
	"hover",
	"selected",
	"line",
	"line-soft",
	"ink",
	"ink-muted",
	"accent",
	"accent-strong",
	"accent-soft",
	"accent-ink",
	"focus",
	"success",
	"success-soft",
	"warning",
	"warning-soft",
	"danger",
	"danger-soft",
	"unit-1",
	"unit-2",
	"unit-3",
	"unit-4",
	"unit-5",
	"unit-6",
	"unit-7",
	"unit-8",
	"unit-ink",
	"diff-added",
	"diff-added-gutter",
	"diff-added-ink",
	"diff-removed",
	"diff-removed-gutter",
	"diff-removed-ink",
	"diff-number",
	"code-foreground",
	"code-token-comment",
	"code-token-constant",
	"code-token-function",
	"code-token-keyword",
	"code-token-link",
	"code-token-parameter",
	"code-token-string",
	"code-token-string-expression",
] as const;

export type ColorRole = (typeof colorRoles)[number];

export interface Theme {
	readonly mode: ThemeMode;
	readonly colors: Readonly<Record<ColorRole, Oklch>>;
	/** Non-colour parts of elevation that depend on the theme, as CSS values: `--shadow-panel`, `--shadow-overlay`, `--color-scrim`. */
	readonly effects: Readonly<Record<"shadow-panel" | "shadow-overlay" | "scrim", string>>;
}

/** Unit colours (#160): one per person, derived from their id; their agent shares it (ADR-0005). */
const unitHues: readonly { readonly hue: number; readonly chroma: number }[] = [
	{ hue: 25, chroma: 0.15 },
	{ hue: 65, chroma: 0.11 },
	{ hue: 135, chroma: 0.12 },
	{ hue: 195, chroma: 0.09 },
	{ hue: 250, chroma: 0.14 },
	{ hue: 295, chroma: 0.17 },
	{ hue: 340, chroma: 0.17 },
	{ hue: 260, chroma: 0.05 },
];

const codeHues = {
	"code-token-constant": { hue: 55, chroma: 0.12 },
	"code-token-function": { hue: 255, chroma: 0.13 },
	"code-token-keyword": { hue: 330, chroma: 0.17 },
	"code-token-parameter": { hue: 30, chroma: 0.08 },
	"code-token-string": { hue: 150, chroma: 0.12 },
	"code-token-string-expression": { hue: 150, chroma: 0.12 },
} as const;

/** AA for text is 4.5; the generator aims a little higher so rounding to 8-bit sRGB can never dip below it. */
const aaText = 4.5;
const margin = 0.1;

/**
 * The colour closest to the background side that still meets `target` against every background: lightness is walked
 * from the background's end of the scale (white in a light theme, black in a dark one) toward the text.
 */
function solveText(
	hue: number,
	chroma: number,
	backgrounds: readonly Oklch[],
	target: number,
	mode: ThemeMode,
): Oklch {
	for (let step = 0; step <= 1000; step++) {
		const candidate = color(mode === "dark" ? step / 1000 : 1 - step / 1000, chroma, hue);
		if (minContrast(candidate, backgrounds) >= target) {
			return candidate;
		}
	}
	throw new Error(`no lightness reaches ${target}:1 for hue ${hue}`);
}

/** Walks lightness from `start` by `direction` (+1 lighter, -1 darker) until `accepts` holds. */
function solveFrom(
	start: number,
	direction: 1 | -1,
	hue: number,
	chroma: number,
	accepts: (candidate: Oklch) => boolean,
): Oklch {
	for (let step = 0; step <= 1000; step++) {
		const candidate = color(start + (direction * step) / 1000, chroma, hue);
		if (accepts(candidate)) {
			return candidate;
		}
		if (candidate.l <= 0 || candidate.l >= 1) {
			break;
		}
	}
	throw new Error(`no lightness from ${start} suits hue ${hue}`);
}

export function generateTheme(inputs: ThemeInputs): Theme {
	const { mode, base, accent } = inputs;
	const dark = mode === "dark";
	const u = (inputs.contrast - 0.5) * 2;
	const extra = Math.max(u, 0);
	/** The unit step of the surface ladder: wider with more contrast. */
	const d = 0.032 * (1 + 0.5 * u);
	const neutral = (l: number, chroma: number = base.chroma) => color(l, chroma, base.hue);

	const surface = dark ? neutral(Math.max(0, 0.17 - 0.17 * extra) + d * 1.25) : neutral(1, 0);
	const canvas = dark ? neutral(surface.l - d * 1.25) : neutral(1 - d);
	const panel = dark ? neutral(surface.l - d * 0.5) : neutral(1 - d * 0.45);
	const sunken = dark ? neutral(canvas.l * 0.95) : neutral(1 - d * 0.8);
	const step = (amount: number) => neutral(surface.l + (dark ? 1 : -1) * d * amount);
	const hover = step(0.8);
	const selected = step(1.8);
	const lineSoft = step(1.4);
	const line =
		inputs.contrast >= 0.9
			? solveText(base.hue, base.chroma, [surface, canvas, panel], 3.2, mode)
			: step(2.6);
	// A person's message sits on a faint accent tint (#398): emphasis only, shape and words carry the distinction. Text
	// (ink, muted, accent) is solved against it like any surface.
	const person = dark
		? color(surface.l + d * 1.4 + 0.038 * extra, 0.03 + 0.02 * extra, accent.h)
		: color(1 - d * 1.2, 0.017, accent.h);
	const surfaces = [surface, canvas, panel, sunken, person, hover, selected];
	// The accent tint is a surface too (a selected row, a "working" pill): text must hold on it.
	const accentSoft = dark
		? color(0.3 - 0.12 * extra, Math.min(0.06, accent.c * 0.4), accent.h)
		: color(0.945 + 0.02 * extra, Math.min(0.04, accent.c * 0.3), accent.h);

	const textTarget = aaText + margin + 2.6 * extra;
	const textSurfaces = [...surfaces, accentSoft];
	const inkInk = solveText(base.hue, base.chroma, textSurfaces, 12 + 3 * extra, mode);
	const inkMuted = solveText(base.hue, base.chroma, textSurfaces, textTarget, mode);

	// Accent: a fill with its own ink on it (buttons, badges), also readable as text on the quiet surfaces.
	const accentInk = dark ? neutral(0.14, 0.01) : color(1, 0, 0);
	const toward = dark ? 1 : -1;
	const quiet = [surface, canvas, panel, sunken, person];
	const accentFill = solveFrom(
		dark ? Math.max(0.72, accent.l) : accent.l,
		toward,
		accent.h,
		accent.c,
		(candidate) =>
			minContrast(candidate, [accentInk]) >= textTarget &&
			minContrast(candidate, quiet) >= textTarget,
	);
	const accentStrong = solveFrom(
		accentFill.l + toward * 0.05,
		toward,
		accent.h,
		accent.c,
		(candidate) => minContrast(candidate, [accentInk, ...surfaces, accentSoft]) >= textTarget,
	);
	const focus = solveFrom(
		accentFill.l,
		toward,
		accent.h,
		accent.c,
		(candidate) => minContrast(candidate, surfaces) >= 3.2 + 1.3 * extra,
	);

	// Status colours: text on the surfaces and on their own tint.
	const status = (hue: number, chroma: number) => {
		const soft = dark
			? color(0.3 - 0.12 * extra, 0.06, hue)
			: color(0.955 + 0.02 * extra, 0.035, hue);
		const text = solveFrom(
			dark ? 0.6 : 0.62,
			toward,
			hue,
			chroma,
			(candidate) => minContrast(candidate, [...surfaces, soft]) >= textTarget,
		);
		return { text, soft };
	};
	const success = status(150, 0.13);
	const warning = status(75, 0.13);
	const danger = status(25, 0.19);

	// Unit colours: initials on them (unit-ink) at AA, rules and hexagons against the page at 3:1 (non-text).
	const unitInk = dark ? neutral(0.14, 0.01) : color(1, 0, 0);
	const unit = (index: number) => {
		const { hue, chroma } = unitHues[index] as { hue: number; chroma: number };
		return solveFrom(
			dark ? 0.76 : 0.55,
			toward,
			hue,
			chroma,
			(candidate) =>
				minContrast(candidate, [unitInk]) >= textTarget &&
				minContrast(candidate, [surface, canvas]) >= 3.1,
		);
	};

	// Diff (#443): an added or removed row is a faint tint of the success or danger hue, its gutter a step stronger. The
	// tints get lighter (light) or darker (high contrast) with contrast: there the left bars and the +/− signs carry
	// the meaning, never the colour alone. Signs and counts (`-ink`) and line numbers hold AA on the tints and the page.
	const diffTint = (hue: number) => {
		const row = dark
			? color(surface.l + 0.06 - 0.035 * extra, 0.045, hue)
			: color(0.962 + 0.025 * extra, 0.03, hue);
		const gutter = dark
			? color(surface.l + 0.11 - 0.045 * extra, 0.06, hue)
			: color(0.915 + 0.045 * extra, 0.05, hue);
		return { row, gutter };
	};
	const diffAdded = diffTint(150);
	const diffRemoved = diffTint(25);
	const diffInk = (hue: number, chroma: number, tint: { row: Oklch; gutter: Oklch }) =>
		solveText(hue, chroma, [...surfaces, tint.row, tint.gutter], textTarget, mode);

	// Code: Shiki's css-variables theme reads these; each keeps AA on the code background, the surfaces around it and
	// the rows of a diff.
	const codeBackgrounds = [sunken, surface, canvas, panel, diffAdded.row, diffRemoved.row];
	const code = (hue: number, chroma: number) =>
		solveText(hue, chroma, codeBackgrounds, textTarget, mode);

	const colors: Record<ColorRole, Oklch> = {
		canvas,
		surface,
		panel,
		"surface-sunken": sunken,
		"surface-person": person,
		hover,
		selected,
		line,
		"line-soft": lineSoft,
		ink: inkInk,
		"ink-muted": inkMuted,
		accent: accentFill,
		"accent-strong": accentStrong,
		"accent-soft": accentSoft,
		"accent-ink": accentInk,
		focus,
		success: success.text,
		"success-soft": success.soft,
		warning: warning.text,
		"warning-soft": warning.soft,
		danger: danger.text,
		"danger-soft": danger.soft,
		"unit-1": unit(0),
		"unit-2": unit(1),
		"unit-3": unit(2),
		"unit-4": unit(3),
		"unit-5": unit(4),
		"unit-6": unit(5),
		"unit-7": unit(6),
		"unit-8": unit(7),
		"unit-ink": unitInk,
		"diff-added": diffAdded.row,
		"diff-added-gutter": diffAdded.gutter,
		"diff-added-ink": diffInk(150, 0.13, diffAdded),
		"diff-removed": diffRemoved.row,
		"diff-removed-gutter": diffRemoved.gutter,
		"diff-removed-ink": diffInk(25, 0.19, diffRemoved),
		"diff-number": solveText(
			base.hue,
			base.chroma,
			[sunken, surface, panel, diffAdded.gutter, diffRemoved.gutter],
			textTarget,
			mode,
		),
		"code-foreground": solveText(base.hue, base.chroma, codeBackgrounds, 9 + 4 * extra, mode),
		"code-token-comment": solveText(base.hue, base.chroma, codeBackgrounds, textTarget, mode),
		"code-token-constant": code(
			codeHues["code-token-constant"].hue,
			codeHues["code-token-constant"].chroma,
		),
		"code-token-function": code(
			codeHues["code-token-function"].hue,
			codeHues["code-token-function"].chroma,
		),
		"code-token-keyword": code(
			codeHues["code-token-keyword"].hue,
			codeHues["code-token-keyword"].chroma,
		),
		"code-token-link": code(accent.h, accent.c),
		"code-token-parameter": code(
			codeHues["code-token-parameter"].hue,
			codeHues["code-token-parameter"].chroma,
		),
		"code-token-string": code(
			codeHues["code-token-string"].hue,
			codeHues["code-token-string"].chroma,
		),
		"code-token-string-expression": code(
			codeHues["code-token-string-expression"].hue,
			codeHues["code-token-string-expression"].chroma,
		),
	};

	const shadowInk = dark ? "oklch(0 0 0" : `oklch(0.2 0.02 ${base.hue}`;
	return {
		mode,
		colors,
		effects: {
			"shadow-panel": `0 1px 2px ${shadowInk} / ${dark ? 0.4 : 0.06})`,
			"shadow-overlay": `0 20px 50px ${shadowInk} / ${dark ? 0.6 : 0.18})`,
			scrim: `${shadowInk} / ${dark ? 0.55 : 0.28})`,
		},
	};
}
