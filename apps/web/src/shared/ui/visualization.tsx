// A ```mermaid or ```vega-lite block drawn as a diagram or chart (ADR-0026). The library loads only when a message
// has such a block. Until it's drawn, and when it can't be, the block shows as code; a failure adds a short note.
import { type ReactNode, useEffect, useId, useRef, useState, useSyncExternalStore } from "react";
import {
	checkVegaLiteSpec,
	type VisualizationKind,
	type VisualizationTheme,
} from "../lib/visualizations";

/** Translated notes for blocks that aren't drawn; shared never translates itself. */
export interface VisualizationLabels {
	/** The Mermaid diagram can't be drawn; `reason` is what Mermaid said (its first line), so a failure is never silent. */
	readonly diagramFailed: (reason: string) => string;
	/** The Vega-Lite spec is invalid. */
	readonly chartFailed: string;
	/** The Vega-Lite spec loads data or links from outside the message. */
	readonly chartRefused: string;
}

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

/** Dark polarity: the dark and high-contrast themes (both dark), or the OS's choice (dark, or more contrast) when no theme is picked. */
function prefersDark(): boolean {
	const theme = document.documentElement.dataset.theme;
	return theme === undefined
		? window.matchMedia(darkScheme).matches || window.matchMedia(moreContrast).matches
		: theme !== "light";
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

export interface VisualizationProps {
	readonly kind: VisualizationKind;
	/** The text of the fenced block. */
	readonly source: string;
	readonly labels: VisualizationLabels;
	/** The block as code: shown while drawing and when it can't be drawn. */
	readonly children: ReactNode;
}

export function Visualization({ kind, source, labels, children }: VisualizationProps) {
	const container = useRef<HTMLDivElement>(null);
	const id = `mermaid-${useId().replace(/[^a-zA-Z0-9_-]/g, "")}`;
	const dark = useSyncExternalStore(subscribeToColorScheme, prefersDark, () => false);
	const [state, setState] = useState<DrawState>("drawing");
	const [reason, setReason] = useState("");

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
			const theme = readTheme(element, dark);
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
			(drawn) => {
				if (!cancelled) {
					setState(drawn);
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
	}, [kind, source, dark, id]);

	const note =
		state === "refused"
			? labels.chartRefused
			: state === "failed"
				? kind === "mermaid"
					? labels.diagramFailed(reason)
					: labels.chartFailed
				: undefined;
	return (
		<figure className="flex flex-col gap-1">
			<div
				ref={container}
				data-visualization={kind}
				data-state={state}
				className="overflow-x-auto [&_svg]:h-auto [&_svg]:max-w-full"
			/>
			{note && <p className="text-danger text-sm">{note}</p>}
			{state !== "drawn" && children}
		</figure>
	);
}
