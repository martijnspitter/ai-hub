/// <reference types="vite/client" />
// src/app/tokens.generated.css is generated from the design tokens and the theme generator. `make gen-tokens` sets
// UPDATE_TOKENS_CSS and rewrites it.
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { generateTokensCss } from "@/shared/design/tokens";

const file = join(
	dirname(fileURLToPath(import.meta.url)),
	"..",
	"src",
	"app",
	"tokens.generated.css",
);

describe("the generated tokens", () => {
	it("are src/app/tokens.generated.css (run make gen-tokens)", () => {
		const generated = generateTokensCss();
		if (process.env.UPDATE_TOKENS_CSS) {
			writeFileSync(file, generated);
		}
		expect(readFileSync(file, "utf8")).toBe(generated);
	});
});
