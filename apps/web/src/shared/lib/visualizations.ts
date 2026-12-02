// Fenced ```mermaid and ```vega-lite blocks in a message body render as a diagram or chart (ADR-0026). This module is
// the pure part: which fences are visualizations, which Vega-Lite specs may be drawn, and the locked-down settings both
// libraries run with. The libraries themselves load lazily (shared/ui/*-renderer.ts), so only types are imported here.
import type { MermaidConfig } from "mermaid";
import type { Loader } from "vega";
import type { EmbedOptions } from "vega-embed";

export type VisualizationKind = "mermaid" | "vega-lite";

const visualizationKinds: ReadonlySet<string> = new Set<VisualizationKind>([
	"mermaid",
	"vega-lite",
]);

/** The visualization a fenced code block asks for, from its `language-…` class; every other fence stays code. */
export function visualizationKind(
	className: string | ReadonlyArray<string | number> | undefined,
): VisualizationKind | undefined {
	const classes = typeof className === "string" ? className.split(/\s+/) : (className ?? []);
	for (const name of classes) {
		const language = String(name).replace(/^language-/, "");
		if (String(name).startsWith("language-") && visualizationKinds.has(language)) {
			return language as VisualizationKind;
		}
	}
	return undefined;
}

export type VegaLiteSpecCheck =
	| { readonly ok: true; readonly spec: Record<string, unknown> }
	/** `invalid`: not a JSON object. `refused`: it would load or link to something outside the message. */
	| { readonly ok: false; readonly reason: "invalid" | "refused" };

/**
 * Keys that make Vega-Lite (or vega-embed) reach outside the message: remote data and images (`url`), loaders, and
 * `usermeta.embedOptions`, which vega-embed merges over our own options (it could turn the safe interpreter off).
 * Popup widgets bound to an element of our page (`bind.element`) are refused as well.
 */
const refusedKeys: ReadonlySet<string> = new Set(["url", "loader", "embedOptions", "element"]);

/** A string that could become a script link (`href` encodings, `mark.href`), ignoring the whitespace and control
 * characters browsers ignore in URLs. */
function isScriptUrl(value: string): boolean {
	const compact = [...value].filter((char) => char > " " && !/\s/.test(char)).join("");
	return /^(?:javascript|vbscript):/i.test(compact);
}

function refuses(value: unknown): boolean {
	if (typeof value === "string") {
		return isScriptUrl(value);
	}
	if (Array.isArray(value)) {
		return value.some(refuses);
	}
	if (value !== null && typeof value === "object") {
		return Object.entries(value).some(([key, entry]) => refusedKeys.has(key) || refuses(entry));
	}
	return false;
}

/** Parses a ```vega-lite block and refuses specs that aren't inline-only (ADR-0026). */
export function checkVegaLiteSpec(source: string): VegaLiteSpecCheck {
	let spec: unknown;
	try {
		spec = JSON.parse(source);
	} catch {
		return { ok: false, reason: "invalid" };
	}
	if (spec === null || typeof spec !== "object" || Array.isArray(spec)) {
		return { ok: false, reason: "invalid" };
	}
	if (refuses(spec)) {
		return { ok: false, reason: "refused" };
	}
	return { ok: true, spec: spec as Record<string, unknown> };
}

const inlineOnly = () => Promise.reject(new Error("charts use inline data only"));

/**
 * The Vega loader charts run with: every load (data, images, specs) is refused, and the only links a mark may open
 * (`href`) are http(s) URLs, in a new tab without an opener.
 */
export const inlineOnlyLoader: Loader = {
	load: inlineOnly,
	http: inlineOnly,
	file: inlineOnly,
	sanitize: (uri, options) => {
		const href = uri.trim();
		if (options.context !== "href" || !/^https?:\/\//i.test(href)) {
			return inlineOnly();
		}
		const link = { href, target: "_blank", rel: "noopener noreferrer" };
		return Promise.resolve(link);
	},
};

/** Our design tokens as plain colours, read from the page when a visualization is drawn. */
export interface VisualizationTheme {
	readonly dark: boolean;
	readonly fontFamily: string;
	readonly ink: string;
	readonly inkMuted: string;
	readonly line: string;
	readonly surface: string;
	readonly surfaceSunken: string;
	readonly accent: string;
	readonly accentSoft: string;
	readonly success: string;
	readonly warning: string;
	readonly danger: string;
}

/**
 * Mermaid settings: strict security (labels are sanitized, click handlers off), no HTML labels, no error graphics
 * inserted into the page. `secure` keys can't be changed by `%%{init}%%` directives or front matter in a diagram.
 */
export function mermaidConfig(theme: VisualizationTheme): MermaidConfig {
	return {
		startOnLoad: false,
		securityLevel: "strict",
		htmlLabels: false,
		flowchart: { htmlLabels: false },
		suppressErrorRendering: true,
		secure: [
			"secure",
			"securityLevel",
			"startOnLoad",
			"maxTextSize",
			"suppressErrorRendering",
			"maxEdges",
			"htmlLabels",
			"dompurifyConfig",
			"theme",
			"themeCSS",
			"themeVariables",
			"fontFamily",
		],
		theme: "base",
		fontFamily: theme.fontFamily,
		themeVariables: {
			darkMode: theme.dark,
			fontFamily: theme.fontFamily,
			background: theme.surface,
			primaryColor: theme.accentSoft,
			primaryTextColor: theme.ink,
			primaryBorderColor: theme.accent,
			secondaryColor: theme.surfaceSunken,
			tertiaryColor: theme.surface,
			lineColor: theme.inkMuted,
			textColor: theme.ink,
		},
	};
}

/**
 * vega-embed options: Vega-Lite only, the CSP-safe expression interpreter (`ast`; vega-embed then evaluates
 * expressions with vega-interpreter instead of `new Function`), no actions menu (it links to an online editor) and no
 * injected styles, and a loader that refuses every load.
 */
export function vegaLiteEmbedOptions(theme: VisualizationTheme): EmbedOptions {
	const text = { labelColor: theme.inkMuted, titleColor: theme.ink };
	return {
		mode: "vega-lite",
		loader: inlineOnlyLoader,
		renderer: "svg",
		ast: true,
		actions: false,
		defaultStyle: false,
		config: {
			background: "transparent",
			font: theme.fontFamily,
			title: { color: theme.ink, subtitleColor: theme.inkMuted },
			axis: { ...text, domainColor: theme.line, gridColor: theme.line, tickColor: theme.line },
			legend: text,
			header: text,
			view: { stroke: theme.line },
			mark: { color: theme.accent },
			range: {
				category: [
					theme.accent,
					theme.warning,
					theme.success,
					theme.danger,
					theme.inkMuted,
					theme.accentSoft,
				],
			},
		},
	};
}
