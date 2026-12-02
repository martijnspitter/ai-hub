// Architecture rules Biome can't express (ADR-0018). Import boundaries live in biome.json; these check file layout.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const src = join(dirname(fileURLToPath(import.meta.url)), "..", "src");

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		return statSync(path).isDirectory() ? files(path) : [path];
	});
}

const all = files(src).map((path) => relative(src, path));
const importsOf = (file: string) =>
	[...readFileSync(join(src, file), "utf8").matchAll(/from\s+"([^"]+)"/g)].map((m) => m[1] ?? "");

const featureFolders = new Set([
	"adapters",
	"commands",
	"repositories",
	"services",
	"store",
	"use-cases",
	"views",
	"types",
]);

describe("web architecture", () => {
	it("views import at most one use case", () => {
		const offenders = all
			.filter((file) => file.endsWith(".view.tsx"))
			.filter((file) => importsOf(file).filter((spec) => spec.endsWith(".use-case")).length > 1);
		expect(offenders).toEqual([]);
	});

	it("every command file has a handler test next to it (it asserts the dispatch count)", () => {
		const missing = all
			.filter((file) => file.endsWith(".command.ts"))
			.filter((file) => !all.includes(file.replace(/\.command\.ts$/, ".command.test.ts")));
		expect(missing).toEqual([]);
	});

	it("features only use the agreed folders, an index.ts and a <feature>.feature.ts", () => {
		const unexpected = all
			.filter((file) => file.startsWith("features/"))
			.filter((file) => {
				const [, feature = "", second = "", third] = file.split("/");
				if (third !== undefined) {
					return !featureFolders.has(second);
				}
				return second !== "index.ts" && second !== `${feature}.feature.ts`;
			});
		expect(unexpected).toEqual([]);
	});

	it("each feature has a public index.ts", () => {
		const features = new Set(
			all.filter((file) => file.startsWith("features/")).map((file) => file.split("/")[1]),
		);
		const missing = [...features].filter(
			(feature) => !all.includes(`features/${feature}/index.ts`),
		);
		expect(missing).toEqual([]);
	});
});
