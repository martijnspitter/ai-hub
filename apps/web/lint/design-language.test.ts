// The design language's one hard rule that Biome can't see (docs/design/04-design-language.md): nothing draws with a raw
// colour. Components use the semantic tokens (`bg-surface`, `text-ink`); the only places that may write colours are the
// token generator (src/shared/design) and the generated CSS. Reading a token at runtime is fine.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const src = join(fileURLToPath(new URL(".", import.meta.url)), "..", "src");

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		return statSync(path).isDirectory() ? files(path) : [path];
	});
}

const checked = files(src)
	.map((path) => relative(src, path))
	.filter(
		(file) =>
			/\.(tsx?|css)$/.test(file) &&
			!file.startsWith("shared/design/") &&
			!file.includes("__tests__/") &&
			!file.endsWith(".gen.ts") &&
			file !== "app/tokens.generated.css" &&
			file !== "app/fonts.css",
	);

const palette =
	/\b(?:bg|text|border|ring|fill|stroke|from|via|to|divide|outline|decoration|shadow|accent|caret)-(?:white|black|slate|gray|grey|zinc|red|green|blue|amber|teal|emerald|yellow|neutral|stone|indigo|orange|pink|purple|violet|sky|cyan|lime|rose|fuchsia)\b/;
const literal = /\b(?:oklch|oklab|rgba?|hsla?|hwb|lab|lch)\(|#[0-9a-fA-F]{6}\b|#[0-9a-fA-F]{8}\b/;

describe("the design language", () => {
	it("has code that draws with semantic tokens only: no palette classes, no colour literals", () => {
		expect(checked.length).toBeGreaterThan(100);
		const offenders = checked.flatMap((file) =>
			readFileSync(join(src, file), "utf8")
				.split("\n")
				.flatMap((line, index) => {
					const code = line.replace(/^\s*(?:\/\/|\*|\/\*).*$/, "");
					return palette.test(code) || literal.test(code)
						? [`${file}:${index + 1}: ${line.trim()}`]
						: [];
				}),
		);
		// `#fff`-style fallbacks that read a token at runtime are the only exception, and they live in use-visualization-drawing.ts.
		expect(
			offenders.filter((line) => !line.startsWith("shared/ui/use-visualization-drawing.ts")),
		).toEqual([]);
	});
});
