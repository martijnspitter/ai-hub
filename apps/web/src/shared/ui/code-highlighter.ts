// Loaded lazily (dynamic import from code-block.tsx), so Shiki stays out of the main bundle (#161). One highlighter
// for the whole app, created on the first code block that needs it, with the JavaScript regex engine (no WASM); each
// grammar loads, in its own chunk, the first time a block in that language shows up.
import {
	createCssVariablesTheme,
	createHighlighterCore,
	type HighlighterCore,
	type LanguageInput,
} from "shiki/core";
import { createJavaScriptRegexEngine } from "shiki/engine/javascript";
import type { CodeLanguage } from "../lib/code-languages";

/** One highlighted piece of a line. */
export interface CodeToken {
	readonly content: string;
	/** A `var(--color-code-token-…)` from our design tokens, so light and dark need no second pass. */
	readonly color: string | undefined;
	readonly italic: boolean;
	readonly bold: boolean;
}

// Colours come from CSS variables (`--color-code-*` in app/tokens.generated.css): the theme follows our tokens and the colour
// scheme by itself.
const theme = createCssVariablesTheme({ name: "hub", variablePrefix: "--color-code-" });

const grammars: Readonly<Record<CodeLanguage, () => LanguageInput>> = {
	c: () => import("shiki/langs/c.mjs"),
	cpp: () => import("shiki/langs/cpp.mjs"),
	csharp: () => import("shiki/langs/csharp.mjs"),
	css: () => import("shiki/langs/css.mjs"),
	diff: () => import("shiki/langs/diff.mjs"),
	dockerfile: () => import("shiki/langs/dockerfile.mjs"),
	go: () => import("shiki/langs/go.mjs"),
	graphql: () => import("shiki/langs/graphql.mjs"),
	html: () => import("shiki/langs/html.mjs"),
	java: () => import("shiki/langs/java.mjs"),
	javascript: () => import("shiki/langs/javascript.mjs"),
	json: () => import("shiki/langs/json.mjs"),
	jsx: () => import("shiki/langs/jsx.mjs"),
	kotlin: () => import("shiki/langs/kotlin.mjs"),
	makefile: () => import("shiki/langs/makefile.mjs"),
	markdown: () => import("shiki/langs/markdown.mjs"),
	php: () => import("shiki/langs/php.mjs"),
	python: () => import("shiki/langs/python.mjs"),
	ruby: () => import("shiki/langs/ruby.mjs"),
	rust: () => import("shiki/langs/rust.mjs"),
	shellscript: () => import("shiki/langs/shellscript.mjs"),
	sql: () => import("shiki/langs/sql.mjs"),
	swift: () => import("shiki/langs/swift.mjs"),
	toml: () => import("shiki/langs/toml.mjs"),
	tsx: () => import("shiki/langs/tsx.mjs"),
	typescript: () => import("shiki/langs/typescript.mjs"),
	xml: () => import("shiki/langs/xml.mjs"),
	yaml: () => import("shiki/langs/yaml.mjs"),
};

let highlighter: Promise<HighlighterCore> | undefined;
const loading = new Map<CodeLanguage, Promise<void>>();

function loadGrammar(shiki: HighlighterCore, language: CodeLanguage): Promise<void> {
	let load = loading.get(language);
	if (!load) {
		load = shiki.loadLanguage(grammars[language]());
		loading.set(language, load);
	}
	return load;
}

/** The code's lines as highlighted tokens (Shiki's `fontStyle` bits: 1 italic, 2 bold). */
export async function highlightCode(code: string, language: CodeLanguage): Promise<CodeToken[][]> {
	highlighter ??= createHighlighterCore({
		themes: [theme],
		langs: [],
		engine: createJavaScriptRegexEngine(),
	});
	const shiki = await highlighter;
	await loadGrammar(shiki, language);
	return shiki.codeToTokensBase(code, { lang: language, theme: "hub" }).map((line) =>
		line.map((token) => ({
			content: token.content,
			color: token.color,
			italic: ((token.fontStyle ?? 0) & 1) !== 0,
			bold: ((token.fontStyle ?? 0) & 2) !== 0,
		})),
	);
}
