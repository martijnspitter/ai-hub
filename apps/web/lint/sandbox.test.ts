// The sandbox guardrail (ADR-0039, decision 4): agent-written HTML is drawn in exactly one place, `shared/ui/sandboxed-frame.tsx`,
// as an `<iframe src>` with `sandbox="allow-scripts"`. Nothing else in the app may draw an iframe, set `srcdoc`, or name
// `allow-same-origin` (which would give the design the app's origin, cookies and storage). Run by `pnpm lint` and the normal test run.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const src = join(dirname(fileURLToPath(import.meta.url)), "..", "src");
const frameFile = "shared/ui/sandboxed-frame.tsx";

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		return statSync(path).isDirectory() ? files(path) : [path];
	});
}

const sources = files(src)
	.map((path) => relative(src, path))
	.filter((file) => /\.(ts|tsx)$/.test(file))
	.filter((file) => !/(^|\/)__tests__\//.test(file) && !/\.test\.tsx?$/.test(file));

const read = (file: string) => readFileSync(join(src, file), "utf8");

/** The code of a file without its comments (a comment may name what the code must not do). */
function codeOf(file: string): string {
	return read(file)
		.replace(/\/\*[\s\S]*?\*\//g, "")
		.replace(/^\s*\/\/.*$/gm, "");
}

describe("the sandboxed frame", () => {
	it("is the only file that draws an iframe, sets srcdoc or names allow-same-origin", () => {
		const offenders = sources
			.filter((file) => file !== frameFile)
			.filter((file) =>
				/<iframe\b|createElement\(\s*["']iframe|srcdoc|allow-same-origin/i.test(codeOf(file)),
			)
			.sort();
		expect(offenders, "only shared/ui/sandboxed-frame.tsx may render an artifact").toEqual([]);
	});

	it("loads a URL in a frame whose sandbox is allow-scripts and nothing else", () => {
		const code = codeOf(frameFile);
		expect(code).toMatch(/<iframe\b/);
		expect(code).toMatch(/sandbox="allow-scripts"/);
		expect(code).toMatch(/referrerPolicy="no-referrer"/);
		expect(code).toMatch(/allow=""/);
		for (const flag of [
			"allow-same-origin",
			"allow-top-navigation",
			"allow-popups",
			"allow-forms",
			"allow-modals",
			"allow-downloads",
			"allow-pointer-lock",
			"srcdoc",
			"dangerouslySetInnerHTML",
			"innerHTML",
		]) {
			expect(code, `the frame must not use ${flag}`).not.toContain(flag);
		}
	});
});
