// Drawing a ```mermaid or ```vega-lite block into an element with the app's theme (ADR-0026). Shared by the block in
// a message and the full-screen viewer, so both show the same sanitised SVG and redraw when the theme changes.
import { type RefObject, useEffect, useId, useState, useSyncExternalStore } from "react";
import {
	checkVegaLiteSpec,
	type VisualizationKind,
	type VisualizationTheme,
} from "../lib/visualizations";

type DrawState = "drawing" | "drawn" | "failed" | "refused";

/** The first line of what a library threw, short enough for a note above the code. */
function reasonOf(error: unknown): string {
	const text = error instanceof Error ? error.message : String(error);
	const line = text.split("\n").find((candidate) => candidate.trim() !== "") ?? text;
	return line.length > 200 ? `${line.slice(0, 200)}…` : line.trim();
}

const darkScheme = "(prefers-color-scheme: dark)";
const moreContrast = "(prefers-contrast: more)";

/** The page's colour scheme changes with the OS (system) or with the theme picker (`data-theme` on <html>). */
function subscribeToColorScheme(onChange: () => void): () => void {
	const queries = [window.matchMedia(darkScheme), window.matchMedia(moreContrast)];
	for (const query of queries) query.addEventListener("change", onChange);
	const observer = new MutationObserver(onChange);
	observer.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
	return () => {
		for (const query of queries) query.removeEventListener("change", onChange);
		observer.disconnect();
	};
}

/**
 * What the drawing's colours come from: the picked theme, or the OS's scheme and contrast when none is. The whole answer, not
 * only its polarity: dark and high contrast are both dark, and a diagram drawn in one has to be drawn again for the other.
 */
function colorScheme(): string {
	const theme = document.documentElement.dataset.theme;
	if (theme !== undefined) return theme;
	if (window.matchMedia(moreContrast).matches) return "system-contrast";
	return window.matchMedia(darkScheme).matches ? "system-dark" : "system-light";
}

/** Dark polarity, as Mermaid and Vega want it: everything but the two light answers. */
function isDark(scheme: string): boolean {
	return scheme !== "light" && scheme !== "system-light";
}

/** Our tokens (`--color-*`, see app/tokens.generated.css) as sRGB hex: Mermaid and Vega can't parse oklch(). */
function readTheme(element: HTMLElement, dark: boolean): VisualizationTheme {
	const style = getComputedStyle(element);
	const canvas = document.createElement("canvas");
	canvas.width = 1;
	canvas.height = 1;
	const context = canvas.getContext("2d", { willReadFrequently: true });
	const token = (name: string, fallback = "#808080"): string => {
		const value = style.getPropertyValue(`--color-${name}`).trim();
		if (!context || value === "") {
			return fallback;
		}
		context.clearRect(0, 0, 1, 1);
		context.fillStyle = value;
		context.fillRect(0, 0, 1, 1);
		const [r = 0, g = 0, b = 0] = context.getImageData(0, 0, 1, 1).data;
		return `#${[r, g, b].map((channel) => channel.toString(16).padStart(2, "0")).join("")}`;
	};
	return {
		dark,
		fontFamily: style.fontFamily,
		ink: token("ink"),
		inkMuted: token("ink-muted"),
		line: token("line"),
		surface: token("surface"),
		surfaceSunken: token("surface-sunken"),
		accent: token("accent"),
		accentSoft: token("accent-soft"),
		success: token("success"),
		warning: token("warning"),
		danger: token("danger"),
	};
}

export interface Drawing {
	readonly state: DrawState;
	/** What the library said when `state` is "failed". */
	readonly reason: string;
	/** How many times the block was drawn: a redraw (a new theme, a new source) replaces the SVG, so it counts up. */
	readonly drawn: number;
}

/** Draws `source` into `container` and again whenever the source or the colour scheme changes. */
export function useVisualizationDrawing(
	container: RefObject<HTMLElement | null>,
	kind: VisualizationKind,
	source: string,
): Drawing {
	const id = `mermaid-${useId().replace(/[^a-zA-Z0-9_-]/g, "")}`;
	const scheme = useSyncExternalStore(subscribeToColorScheme, colorScheme, () => "light");
	const [state, setState] = useState<DrawState>("drawing");
	const [reason, setReason] = useState("");
	const [drawn, setDrawn] = useState(0);

	useEffect(() => {
		const element = container.current;
		if (!element) {
			return;
		}
		let cancelled = false;
		let release: (() => void) | undefined;
		// Each run draws into its own target, so a run that was overtaken only ever touches a detached element.
		const target = document.createElement("div");
		element.replaceChildren(target);
		const draw = async (): Promise<DrawState> => {
			const theme = readTheme(element, isDark(scheme));
			if (kind === "mermaid") {
				const { renderMermaid } = await import("./mermaid-renderer");
				await renderMermaid(target, id, source, theme);
				return "drawn";
			}
			const check = checkVegaLiteSpec(source);
			if (!check.ok) {
				return check.reason === "refused" ? "refused" : "failed";
			}
			const { renderVegaLite } = await import("./vega-lite-renderer");
			const finalize = await renderVegaLite(target, check.spec, theme);
			if (cancelled) {
				finalize();
			} else {
				release = finalize;
			}
			return "drawn";
		};
		setState("drawing");
		draw().then(
			(result) => {
				if (!cancelled) {
					setState(result);
					if (result === "drawn") {
						setDrawn((count) => count + 1);
					}
				}
			},
			(error: unknown) => {
				// Logged in every build, not only dev: a block that falls back to code must be explainable from the console.
				console.error(`The ${kind} block couldn't be drawn:`, error);
				if (!cancelled) {
					element.replaceChildren();
					setReason(reasonOf(error));
					setState("failed");
				}
			},
		);
		return () => {
			cancelled = true;
			release?.();
			element.replaceChildren();
		};
	}, [container, kind, source, scheme, id]);

	return { state, reason, drawn };
}
