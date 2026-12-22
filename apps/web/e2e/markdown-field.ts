// Shared by the specs of the Markdown fields of forms and dialogs (ADR-0040, #820 PR 3): waiting for the rich field, and the
// one thing each of them has to do: a list, a code block and a link made without typing a character of syntax.
import { expect, type Locator, type Page } from "./fixtures";

export const mod = process.platform === "darwin" ? "Meta" : "Control";

/** To the end of the text: `End` only scrolls on a Mac. */
export const toEnd = process.platform === "darwin" ? "Meta+ArrowDown" : "Control+End";

/** The Markdown editor inside `scope`. */
export const editorIn = (scope: Locator | Page) => scope.locator("[data-markdown-editor]");

/** The editor is the rich field: its chunk has loaded and the empty field has swapped. */
export async function expectRich(scope: Locator | Page) {
	await expect(editorIn(scope)).toHaveAttribute("data-implementation", "rich");
}

/** What `writeListCodeAndLink` writes, as Markdown. */
export const listCodeAndLink =
	"- first\n- second\n\n```\ngo test ./...\n```\n\n[the docs](https://example.com/docs)";

/**
 * A list, a code block and a link, with the toolbar and `⌘⇧K` only, in a field where `↵` is a line (a form): `↵` continues
 * the list and ends it on an empty item, inside the code block it is a line, and `⇧↵` leaves the block.
 */
export async function writeListCodeAndLink(page: Page, scope: Locator, field: Locator) {
	const toolbar = scope.getByRole("toolbar", { name: "Formatting" });
	await field.click();
	await toolbar.getByRole("button", { name: "Bulleted list" }).click();
	await page.keyboard.type("first");
	await page.keyboard.press("Enter");
	await page.keyboard.type("second");
	await page.keyboard.press("Enter");
	await page.keyboard.press("Enter");
	await expect(field.locator("ul > li")).toHaveText(["first", "second"]);

	await toolbar.getByRole("button", { name: "Code block" }).click();
	await page.keyboard.type("go test ./...");
	await page.keyboard.press("Shift+Enter");

	await page.keyboard.type("the docs");
	for (let i = 0; i < "the docs".length; i++) await page.keyboard.press("Shift+ArrowLeft");
	await page.keyboard.press(`${mod}+Shift+k`);
	const bar = scope.getByRole("textbox", { name: "Link address" });
	await bar.fill("https://example.com/docs");
	await bar.press("Enter");
	await expect(field.locator("a")).toHaveAttribute("href", "https://example.com/docs");
}
