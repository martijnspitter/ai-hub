// Where the specs write their screenshots (#301). They are review material, not documentation: they land in
// apps/web/screenshots/ (gitignored; CI uploads it as the `screenshots` artifact and links it in a PR comment).
// Only the few images a doc references live in docs/screenshots/, written on purpose with DOC_SCREENSHOTS=1.
import { mkdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));

/** The path for a review screenshot called name; creates the folder. */
export function screenshotPath(name: string): string {
	const dir = process.env.SCREENSHOT_DIR ?? join(here, "..", "screenshots");
	mkdirSync(dir, { recursive: true });
	return join(dir, name);
}

/** The path for a screenshot a doc references (docs/screenshots/); creates the folder. */
export function docScreenshotPath(name: string): string {
	const dir = join(here, "..", "..", "..", "docs", "screenshots");
	mkdirSync(dir, { recursive: true });
	return join(dir, name);
}
