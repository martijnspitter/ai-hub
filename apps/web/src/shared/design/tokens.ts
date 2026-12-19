// Turns tokens.json (DTCG) and the theme generator into src/app/tokens.generated.css. Pure: the file is written by
// lint/design-tokens.test.ts under `make gen-tokens`, which also fails while the committed file is stale.
import { formatOklch, type Oklch } from "./oklch";
import {
	type ColorRole,
	colorRoles,
	generateTheme,
	type Theme,
	type ThemeInputs,
} from "./theme-generator";
import tokensJson from "./tokens.json";

/** The themes the app ships. `system` is no theme: it follows the operating system between light and dark. */
export const themeIds = ["light", "dark", "high-contrast"] as const;
export type ThemeId = (typeof themeIds)[number];

interface Token {
	readonly $type?: string;
	readonly $value: unknown;
}

type Tree = { readonly [key: string]: Tree | Token | string };

const isToken = (node: unknown): node is Token =>
	typeof node === "object" && node !== null && "$value" in node;

/** Every token with its dotted path, in file order. */
export function flattenTokens(tree: Tree, prefix = ""): [string, Token][] {
	return Object.entries(tree).flatMap(([key, node]) => {
		if (key.startsWith("$") || typeof node === "string") {
			return [];
		}
		const path = prefix === "" ? key : `${prefix}.${key}`;
		return isToken(node) ? [[path, node]] : flattenTokens(node, path);
	});
}

/** The CSS custom property of a token, or null when only the generator reads it (colour inputs, themes). */
const cssNames: readonly [RegExp, (rest: string) => string][] = [
	[/^primitive\.font\.family\.(.+)$/, (rest) => `--font-${rest}`],
	[/^primitive\.font\.size\.(.+)$/, (rest) => `--text-${rest}`],
	[/^primitive\.font\.weight\.(.+)$/, (rest) => `--font-weight-${rest}`],
	[/^primitive\.space\.unit$/, () => "--spacing"],
	[/^primitive\.radius\.(.+)$/, (rest) => `--radius-${rest}`],
	[/^primitive\.duration\.(.+)$/, (rest) => `--duration-${rest}`],
	[/^primitive\.easing\.(.+)$/, (rest) => `--ease-${rest}`],
	[/^semantic\.radius\.(.+)$/, (rest) => `--radius-${rest}`],
	[/^semantic\.motion\.duration$/, () => "--duration-default"],
	[/^semantic\.motion\.easing$/, () => "--ease-default"],
	[/^semantic\.container\.(.+)$/, (rest) => `--container-${rest}`],
	[/^component\.sidebar\.width$/, () => "--size-sidebar"],
	[/^component\.sidebar\.background$/, () => "--color-sidebar"],
	[/^component\.side-panel\.width$/, () => "--size-side-panel"],
	[/^component\.diff-panel\.width$/, () => "--size-diff-panel"],
	[/^component\.reference-tag\.title-max$/, () => "--reference-title-max"],
];

export function cssNameOf(path: string): string | null {
	for (const [pattern, name] of cssNames) {
		const match = pattern.exec(path);
		if (match) {
			return name(match[1] ?? "");
		}
	}
	return null;
}

const reference = /^\{([^}]+)\}$/;

/** A DTCG value as CSS; a `{path}` reference becomes `var(--…)` of the token it names. */
function cssValue(token: Token, byPath: ReadonlyMap<string, Token>): string {
	const { $value: value } = token;
	if (typeof value === "string") {
		const path = reference.exec(value)?.[1];
		if (path === undefined) {
			return value;
		}
		const colour = /^semantic\.color\.(.+)$/.exec(path)?.[1];
		if (colour !== undefined) {
			if (!(colorRoles as readonly string[]).includes(colour)) {
				throw new Error(`unknown colour role in ${value}`);
			}
			return `var(--color-${colour})`;
		}
		const name = cssNameOf(path);
		if (!byPath.has(path) || name === null) {
			throw new Error(`unresolved token reference ${value}`);
		}
		return `var(${name})`;
	}
	if (typeof value === "number") {
		return String(value);
	}
	if (Array.isArray(value)) {
		return token.$type === "cubicBezier"
			? `cubic-bezier(${value.join(", ")})`
			: value.map((family: string) => (/\s/.test(family) ? `"${family}"` : family)).join(", ");
	}
	const { value: amount, unit } = value as { value: number; unit: string };
	return `${amount}${unit}`;
}

/** Input 1 and 2 (colour primitives) and each theme's mode and contrast, as the generator takes them. */
export function themeInputs(
	tokens: Tree = tokensJson as unknown as Tree,
): Record<ThemeId, ThemeInputs> {
	const byPath = new Map(flattenTokens(tokens));
	const component = (path: string, index: number): number => {
		const token = byPath.get(path);
		const components = (token?.$value as { components?: number[] } | undefined)?.components;
		const value = components?.[index];
		if (value === undefined) {
			throw new Error(`missing colour primitive ${path}`);
		}
		return value;
	};
	const scalar = (path: string): unknown => {
		const token = byPath.get(path);
		if (!token) {
			throw new Error(`missing token ${path}`);
		}
		const path2 = typeof token.$value === "string" ? reference.exec(token.$value)?.[1] : undefined;
		return path2 === undefined ? token.$value : scalar(path2);
	};
	const accent: Oklch = {
		l: component("primitive.color.accent", 0),
		c: component("primitive.color.accent", 1),
		h: component("primitive.color.accent", 2),
	};
	const base = {
		hue: component("primitive.color.base", 2),
		chroma: component("primitive.color.base", 1),
	};
	const inputs = (id: ThemeId): ThemeInputs => ({
		mode: scalar(`semantic.theme.${id}.mode`) as ThemeInputs["mode"],
		contrast: scalar(`semantic.theme.${id}.contrast`) as number,
		base,
		accent,
	});
	return { light: inputs("light"), dark: inputs("dark"), "high-contrast": inputs("high-contrast") };
}

export function generateThemes(tokens?: Tree): Record<ThemeId, Theme> {
	const inputs = themeInputs(tokens);
	return {
		light: generateTheme(inputs.light),
		dark: generateTheme(inputs.dark),
		"high-contrast": generateTheme(inputs["high-contrast"]),
	};
}

const declarations = (theme: Theme, indent: string): string =>
	[
		...colorRoles.map(
			(role: ColorRole) => `${indent}--color-${role}: ${formatOklch(theme.colors[role])};`,
		),
		`${indent}--color-scrim: ${theme.effects.scrim};`,
		`${indent}--shadow-panel: ${theme.effects["shadow-panel"]};`,
		`${indent}--shadow-overlay: ${theme.effects["shadow-overlay"]};`,
	].join("\n");

/** The whole of src/app/tokens.generated.css. */
export function generateTokensCss(tokens: Tree = tokensJson as unknown as Tree): string {
	const flat = flattenTokens(tokens);
	const byPath = new Map(flat);
	const themes = generateThemes(tokens);
	const layers = ["primitive", "semantic", "component"].map((layer) =>
		flat
			.filter(([path]) => path.startsWith(`${layer}.`))
			.flatMap(([path, token]) => {
				const name = cssNameOf(path);
				return name === null ? [] : [`\t${name}: ${cssValue(token, byPath)};`];
			})
			.join("\n"),
	);
	const otherThemes = themeIds.filter((id) => id !== "light");
	return `/*
 * Generated by \`make gen-tokens\` from src/shared/design/tokens.json and the theme generator
 * (src/shared/design/theme-generator.ts). Don't edit: change the tokens or the generator and regenerate.
 * lint/design-tokens.test.ts fails while this file is stale.
 */

/* Primitive, semantic and component tokens, then the light theme (the default). Static: \`data-unit\` rules and Shiki read them with var(). */
@theme static {
${layers[0]}

${layers[1]}

${layers[2]}

${declarations(themes.light, "\t")}
}

:root {
	color-scheme: light;
}

${otherThemes
	.map(
		(id) => `:root[data-theme="${id}"] {
	color-scheme: ${themes[id].mode};
${declarations(themes[id], "\t")}
}
`,
	)
	.join("\n")}
/* \`system\` leaves data-theme off and follows the operating system: dark, and high contrast (which wins) when it asks for more contrast. */
@media (prefers-color-scheme: dark) {
	:root:not([data-theme]) {
		color-scheme: dark;
${declarations(themes.dark, "\t\t")}
	}
}

@media (prefers-contrast: more) {
	:root:not([data-theme]) {
		color-scheme: dark;
${declarations(themes["high-contrast"], "\t\t")}
	}
}
`;
}
