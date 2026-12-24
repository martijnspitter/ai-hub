import { readdirSync, readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

// Specs must take `test` and `expect` from ./fixtures (it fails a test on an unmocked /v1 call), not from Playwright.
const e2eDir = new URL("../e2e", import.meta.url).pathname;

const specs = () => readdirSync(e2eDir).filter((file) => file.endsWith(".spec.ts"));

// The uses that exist today (#473); lower a number when you remove one, never raise it.
const firstAfterRoleAllowed: Record<string, number> = {
	"agent-cockpit.spec.ts": 2,
	"approval-card.spec.ts": 4,
	"ask-undo.spec.ts": 1,
	"breakpoint.spec.ts": 3,
	"cards.spec.ts": 2,
	"chat.spec.ts": 1,
	"code-blocks.spec.ts": 1,
	"command-centre.spec.ts": 2,
	"delete-message.spec.ts": 2,
	"design-screenshots.spec.ts": 1,
	"edit-message.spec.ts": 1,
	"handoffs.spec.ts": 2,
	"names.spec.ts": 1,
	"older-threads.spec.ts": 2,
	"onboarding.spec.ts": 1,
	"quiet-polish.spec.ts": 2,
	"reactions.spec.ts": 1,
	"reference-links.spec.ts": 1,
	"search.spec.ts": 5,
	"select-theme.spec.ts": 2,
	"server-info.spec.ts": 1,
	"stop-views.spec.ts": 2,
	"thread-close.spec.ts": 1,
	"thread-layout.spec.ts": 2,
	"thread-panel.spec.ts": 1,
	"threads.spec.ts": 1,
	"visualizations.spec.ts": 3,
	"work.spec.ts": 5,
	"workshop.spec.ts": 2,
};

describe("e2e specs", () => {
	it("import test from the fixture, not from @playwright/test", () => {
		const offenders = readdirSync(e2eDir)
			.filter((file) => file.endsWith(".spec.ts"))
			.filter((file) =>
				/import\s*(?!type\b)\{[^}]*\b(test|expect)\b[^}]*\}\s*from\s*["']@playwright\/test["']/.test(
					readFileSync(`${e2eDir}/${file}`, "utf8"),
				),
			);
		expect(offenders).toEqual([]);
	});

	it("don't wait with waitForTimeout: settle on state (e2e/settle.ts)", () => {
		const offenders = specs().filter((file) =>
			/\bwaitForTimeout\(/.test(readFileSync(`${e2eDir}/${file}`, "utf8")),
		);
		expect(offenders).toEqual([]);
	});

	// `getByRole(...).first()` hides a second match the spec didn't mean: name the one you want. This is a ratchet: the
	// existing uses are counted per file, and a spec may not add one.
	it("don't add .first() after getByRole", () => {
		const counts: Record<string, number> = {};
		for (const file of specs()) {
			const n = readFileSync(`${e2eDir}/${file}`, "utf8")
				.split("\n")
				.filter((line) => /getByRole\(.*\)\.first\(\)/.test(line)).length;
			if (n > 0) counts[file] = n;
		}
		const grown = Object.entries(counts).filter(
			([file, n]) => n > (firstAfterRoleAllowed[file] ?? 0),
		);
		expect(grown, "specs with more .first() after getByRole than allowed").toEqual([]);
	});

	// A test per theme loads the whole app three times for one DOM (#876). The specs of what a theme switch *does* are the
	// exception: their subject is the switch itself.
	it("don't have a test per theme: one page, shot in each (e2e/themes.ts)", () => {
		const aboutTheSwitch = ["select-theme.spec.ts", "theme-switch.spec.ts", "theme.spec.ts"];
		const offenders = specs().filter(
			(file) =>
				!aboutTheSwitch.includes(file) &&
				/\b(test|test\.describe)\(\s*`[^`]*\$\{theme\b/.test(
					readFileSync(`${e2eDir}/${file}`, "utf8"),
				),
		);
		expect(offenders).toEqual([]);
	});
});
