import { describe, expect, it } from "vitest";
import {
	checkVegaLiteSpec,
	inlineOnlyLoader,
	mermaidConfig,
	type VisualizationTheme,
	vegaLiteEmbedOptions,
	visualizationKind,
} from "../visualizations";

const theme: VisualizationTheme = {
	dark: false,
	fontFamily: "system-ui",
	ink: "#222222",
	inkMuted: "#666666",
	line: "#dddddd",
	surface: "#ffffff",
	surfaceSunken: "#f4f4f4",
	accent: "#008080",
	accentSoft: "#e0f4f4",
	success: "#2e7d32",
	warning: "#9a6700",
	danger: "#c62828",
};

const bars = {
	$schema: "https://vega.github.io/schema/vega-lite/v6.json",
	data: { values: [{ lane: "daily", prs: 3 }] },
	mark: "bar",
	encoding: { x: { field: "lane" }, y: { field: "prs", type: "quantitative" } },
};

describe("visualizationKind", () => {
	it("finds mermaid and vega-lite fences; every other fence stays code", () => {
		expect(visualizationKind(["language-mermaid"])).toBe("mermaid");
		expect(visualizationKind("language-vega-lite")).toBe("vega-lite");
		expect(visualizationKind(["language-vega"])).toBeUndefined();
		expect(visualizationKind(["language-go"])).toBeUndefined();
		expect(visualizationKind(["mermaid"])).toBeUndefined();
		expect(visualizationKind(undefined)).toBeUndefined();
	});
});

describe("checkVegaLiteSpec", () => {
	it("accepts a spec with inline data", () => {
		expect(checkVegaLiteSpec(JSON.stringify(bars))).toEqual({ ok: true, spec: bars });
	});

	it("calls anything that isn't a JSON object invalid", () => {
		expect(checkVegaLiteSpec("{ mark: bar")).toEqual({ ok: false, reason: "invalid" });
		expect(checkVegaLiteSpec("[1, 2]")).toEqual({ ok: false, reason: "invalid" });
		expect(checkVegaLiteSpec("null")).toEqual({ ok: false, reason: "invalid" });
	});

	it.each([
		["remote data", { ...bars, data: { url: "https://example.test/data.csv" } }],
		["remote data in a layer", { layer: [{ ...bars, data: { url: "data/cars.json" } }] }],
		[
			"a remote lookup",
			{
				...bars,
				transform: [{ lookup: "lane", from: { data: { url: "https://example.test/l.json" } } }],
			},
		],
		["remote images", { ...bars, mark: "image", encoding: { url: { field: "src" } } }],
		["loader options", { ...bars, loader: { baseURL: "https://example.test/" } }],
		[
			"embed options from usermeta",
			{
				...bars,
				usermeta: { embedOptions: { ast: false, config: "https://example.test/c.json" } },
			},
		],
		[
			"a javascript: link",
			{ ...bars, encoding: { ...bars.encoding, href: { value: "javascript:alert(1)" } } },
		],
		[
			"a javascript: link hidden with case and whitespace",
			{ ...bars, mark: { type: "bar", href: " Java\tScript:alert(1)" } },
		],
		[
			"a javascript: link in the data",
			{
				...bars,
				data: { values: [{ lane: "daily", link: "javascript:alert(1)" }] },
				encoding: { ...bars.encoding, href: { field: "link" } },
			},
		],
		[
			"an input bound to an element of the page",
			{ ...bars, params: [{ name: "p", bind: { input: "range", element: "#composer" } }] },
		],
	])("refuses %s", (_, spec) => {
		expect(checkVegaLiteSpec(JSON.stringify(spec))).toEqual({ ok: false, reason: "refused" });
	});

	it("keeps http(s) links", () => {
		const spec = {
			...bars,
			encoding: { ...bars.encoding, href: { value: "https://example.test" } },
		};
		expect(checkVegaLiteSpec(JSON.stringify(spec)).ok).toBe(true);
	});
});

describe("inlineOnlyLoader", () => {
	it("refuses every load", async () => {
		await expect(inlineOnlyLoader.load("https://example.test/data.csv")).rejects.toThrow();
		await expect(inlineOnlyLoader.http("https://example.test/data.csv", {})).rejects.toThrow();
		await expect(inlineOnlyLoader.file("/etc/hosts")).rejects.toThrow();
		await expect(
			inlineOnlyLoader.sanitize("https://example.test/a.png", { context: "image" }),
		).rejects.toThrow();
	});

	it("only opens http(s) links, in a new tab without an opener", async () => {
		await expect(
			inlineOnlyLoader.sanitize("https://example.test", { context: "href" }),
		).resolves.toEqual({
			href: "https://example.test",
			target: "_blank",
			rel: "noopener noreferrer",
		});
		await expect(
			inlineOnlyLoader.sanitize("javascript:alert(1)", { context: "href" }),
		).rejects.toThrow();
		await expect(
			inlineOnlyLoader.sanitize("data:text/html,x", { context: "href" }),
		).rejects.toThrow();
	});
});

describe("mermaidConfig", () => {
	it("runs strict, without HTML labels, and diagrams can't change that", () => {
		const config = mermaidConfig(theme);
		expect(config.securityLevel).toBe("strict");
		expect(config.htmlLabels).toBe(false);
		expect(config.flowchart?.htmlLabels).toBe(false);
		expect(config.startOnLoad).toBe(false);
		expect(config.secure).toEqual(
			expect.arrayContaining([
				"securityLevel",
				"htmlLabels",
				"dompurifyConfig",
				"themeCSS",
				"themeVariables",
			]),
		);
	});

	it("follows the theme", () => {
		expect(mermaidConfig({ ...theme, dark: true }).themeVariables).toMatchObject({
			darkMode: true,
			primaryTextColor: theme.ink,
			primaryBorderColor: theme.accent,
		});
	});
});

describe("vegaLiteEmbedOptions", () => {
	it("compiles Vega-Lite only, with the CSP-safe interpreter, no actions and a loader that loads nothing", () => {
		const options = vegaLiteEmbedOptions(theme);
		expect(options).toMatchObject({
			mode: "vega-lite",
			ast: true,
			actions: false,
			defaultStyle: false,
			loader: inlineOnlyLoader,
		});
		expect(options.config).toMatchObject({
			background: "transparent",
			mark: { color: theme.accent },
		});
	});
});
