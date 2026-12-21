/// <reference lib="dom" />

// The Markdown editor (ADR-0040, #820), on the workshop's specimen: what a person types and pastes becomes formatting and
// the value stays the Markdown (the read-out under each specimen is what the field reports), `↵` sends and `⇧↵` continues,
// an open fence takes `↵`, `⌘⇧K` links, and the textarea is swapped for the rich field only while nobody is typing.
import { expect, type Locator, type Page, test } from "./fixtures";
import { mockEventStream, mockServerInfo, mockSession } from "./hub-mocks";
import { nextFrames } from "./settle";

test.use({ richEditor: true });

async function open(page: Page, part = "states") {
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
	await page.setViewportSize({ width: 1440, height: 2400 });
	await page.goto(`/workshop?only=markdown-editor&part=${part}`);
	await expect(page.locator("#workshop-markdown-editor")).toBeVisible();
}

const specimen = (page: Page, state: string) => page.locator(`[data-state="${state}"]`);
const frame = (scope: Locator) => scope.locator("[data-markdown-editor]");
const field = (scope: Locator) => scope.getByRole("textbox", { name: "Message" });
const markdown = (scope: Locator) => scope.locator('[data-readout="markdown"]');
const sent = (scope: Locator) => scope.locator('[data-readout="sent"] > li');
const mod = process.platform === "darwin" ? "Meta" : "Control";

/** The empty specimen with the rich field showing and focused. */
async function rich(page: Page, state = "empty") {
	await open(page);
	const scope = specimen(page, state);
	await expect(frame(scope)).toHaveAttribute("data-implementation", "rich");
	await field(scope).click();
	return scope;
}

/** Pastes `data` into the field as the browser would: a `paste` event with these flavours, after the last key was handled. */
async function paste(target: Locator, data: Record<string, string>) {
	await target.page().evaluate(() => new Promise((resolve) => requestAnimationFrame(resolve)));
	await target.evaluate((element, flavours) => {
		const transfer = new DataTransfer();
		for (const [type, value] of Object.entries(flavours)) transfer.setData(type, value);
		element.dispatchEvent(
			new ClipboardEvent("paste", { clipboardData: transfer, bubbles: true, cancelable: true }),
		);
	}, data);
}

test.describe("the rich field", () => {
	test("typing the syntax makes the formatting, and the value is the Markdown", async ({
		page,
	}) => {
		const scope = await rich(page);
		await page.keyboard.type("**bold** and *em* and `code` and ~~gone~~ text");
		await expect(field(scope).locator("strong")).toHaveText("bold");
		await expect(field(scope).locator("em")).toHaveText("em");
		await expect(field(scope).locator("code")).toHaveText("code");
		await expect(field(scope).locator("del")).toHaveText("gone");
		await expect(markdown(scope)).toHaveText("**bold** and *em* and `code` and ~~gone~~ text");
		await expect(scope.locator('[data-readout="caret"]')).toHaveText(
			"▸ bold and em and code and gone text",
		);
	});

	test("`- ` starts a list, `⇧↵` continues it and an empty item ends it", async ({ page }) => {
		const scope = await rich(page);
		await page.keyboard.type("- one");
		await expect(field(scope).locator("ul > li")).toHaveCount(1);
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.type("two");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.type("after");
		await expect(markdown(scope)).toHaveText("- one\n- two\n\nafter");
		await expect(sent(scope)).toHaveCount(0);
	});

	test("`1. ` starts a numbered list, `> ` a quote and `# ` a heading", async ({ page }) => {
		const scope = await rich(page);
		await page.keyboard.type("1. first");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.type("second");
		await expect(markdown(scope)).toHaveText("1. first\n2. second");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.type("> said");
		await expect(field(scope).locator("blockquote")).toHaveText("said");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.type("# Title");
		await expect(field(scope).locator("h1")).toHaveText("Title");
	});

	test("an open fence takes `↵`; `⇧↵` leaves the block and `⌘↵` sends from inside it", async ({
		page,
	}) => {
		const scope = await rich(page);
		await page.keyboard.type("```go");
		await page.keyboard.press("Enter");
		await expect(field(scope).locator("pre")).toBeVisible();
		await page.keyboard.type("x := a_b");
		await page.keyboard.press("Enter");
		await page.keyboard.type("y := 2");
		await expect(sent(scope)).toHaveCount(0);
		await expect(markdown(scope)).toHaveText("```go\nx := a_b\ny := 2\n```");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.type("done");
		await expect(markdown(scope)).toHaveText("```go\nx := a_b\ny := 2\n```\n\ndone");
		await page.keyboard.press(`${mod}+Enter`);
		await expect(sent(scope)).toHaveText(["```go\nx := a_b\ny := 2\n```\n\ndone"]);
		await expect(markdown(scope)).toHaveText("");
	});

	test("a fence with a space after it, in a hyphenated language, is a code block too", async ({
		page,
	}) => {
		const scope = await rich(page);
		await page.keyboard.type("```vega-lite ");
		await expect(field(scope).locator("pre")).toBeVisible();
		await page.keyboard.type('{"a": 1}');
		await expect(markdown(scope)).toHaveText('```vega-lite\n{"a": 1}\n```');
	});

	test("`↵` sends a paragraph, a list item and a quote; the field is empty after", async ({
		page,
	}) => {
		const scope = await rich(page);
		await page.keyboard.type("- item");
		await page.keyboard.press("Enter");
		await page.keyboard.type("> quoted");
		await page.keyboard.press("Enter");
		await page.keyboard.type("plain");
		await page.keyboard.press("Enter");
		await expect(sent(scope)).toHaveText(["- item", "> quoted", "plain"]);
		await expect(markdown(scope)).toHaveText("");
	});

	test("tokens come out as typed: nothing is escaped inside a word", async ({ page }) => {
		const scope = await rich(page);
		// Fake values of the secret guard's shapes (ADR-0012), built from pieces: none was ever a credential, and the guard
		// reads the diff of this file.
		const typed = [
			`hubt_${"Ab3dE5gH7j".repeat(4)}K9m`,
			`ghp_${"AbCd".repeat(9)}`,
			"hubt_abc123_def456 and ghp_AbCd_efGh1234",
			"snake_case_word src/a_b/c_d.go:12 #812 ENG-1234 acme/web-app#812 @anna/agent Q&A 2 * 3",
		];
		for (const text of typed) {
			await page.keyboard.type(text);
			await page.keyboard.press("Enter");
		}
		await expect(sent(scope)).toHaveText(typed);
	});

	test("Markdown pasted becomes formatting", async ({ page }) => {
		const scope = await rich(page);
		const source =
			"## Plan\n\n- [x] done\n- [ ] open `a_b`\n\n> note\n\n| a | b |\n| --- | --- |\n| 1 | 2 |";
		await paste(field(scope), { "text/plain": source });
		await expect(field(scope).locator("h2")).toHaveText("Plan");
		await expect(field(scope).locator("li")).toHaveCount(2);
		await expect(field(scope).locator("blockquote")).toHaveText("note");
		await expect(field(scope).locator("table")).toBeVisible();
		await expect(markdown(scope)).toHaveText(source);
	});

	test("a log pasted becomes a code block, with an offer to paste it as text", async ({ page }) => {
		const scope = await rich(page);
		const log = [
			"2026-12-20T10:21:03Z INFO hub-server starting",
			"2026-12-20T10:21:04Z WARN slow_query took=1.2s",
			"2026-12-20T10:21:05Z ERROR runner_lost id=run_abc",
			"2026-12-20T10:21:06Z INFO stopping",
		].join("\n");
		await paste(field(scope), { "text/plain": log });
		await expect(field(scope).locator("pre")).toBeVisible();
		await expect(markdown(scope)).toHaveText(`\`\`\`\n${log}\n\`\`\``);
		await expect(scope.getByRole("status")).toContainText("Pasted as a code block.");
		await scope.getByRole("button", { name: "Paste as text" }).click();
		await expect(field(scope).locator("pre")).toHaveCount(0);
		await expect(scope.getByRole("status")).toHaveCount(0);
		await expect(markdown(scope)).toHaveText(log);
	});

	test("one undo turns a pasted log back into the text", async ({ page }) => {
		const scope = await rich(page);
		const log = ["INFO a", "WARN b", "ERROR c", "DEBUG d"].join("\n");
		await paste(field(scope), { "text/plain": log });
		await expect(field(scope).locator("pre")).toBeVisible();
		await page.keyboard.press(`${mod}+z`);
		await expect(field(scope).locator("pre")).toHaveCount(0);
		await expect(markdown(scope)).toHaveText(log);
	});

	test("rich text from a page is read against the schema, and copied styles are dropped", async ({
		page,
	}) => {
		const scope = await rich(page);
		await paste(field(scope), {
			"text/plain": "Title\nfirst second",
			"text/html":
				'<h3 style="color:red">Title</h3><p>first <b style="font-size:40px">second</b> <a href="https://example.com/a_b">link</a></p><img src="https://example.com/x.png">',
		});
		await expect(field(scope).locator("h3")).toHaveText("Title");
		await expect(markdown(scope)).toHaveText(
			"### Title\n\nfirst **second** [link](https://example.com/a_b)",
		);
	});

	test("a paste inside a code block is literal", async ({ page }) => {
		const scope = await rich(page);
		await page.keyboard.type("```");
		await page.keyboard.press("Enter");
		await paste(field(scope), { "text/plain": "# not a heading\n- not a list" });
		await expect(markdown(scope)).toHaveText("```\n# not a heading\n- not a list\n```");
	});

	test("`⌘⇧K` asks for an address over the selection and makes the link", async ({ page }) => {
		const scope = await rich(page);
		await page.keyboard.type("see the docs now");
		for (let i = 0; i < " now".length; i++) await page.keyboard.press("ArrowLeft");
		for (let i = 0; i < "docs".length; i++) await page.keyboard.press("Shift+ArrowLeft");
		await page.keyboard.press(`${mod}+Shift+K`);
		const address = scope.getByRole("textbox", { name: "Link address" });
		await expect(address).toBeFocused();
		await address.fill("javascript:alert(1)");
		await address.press("Enter");
		await expect(scope.getByRole("alert")).toHaveText("That isn't a web or mail address.");
		await address.fill("example.com/docs_v2");
		await address.press("Enter");
		await expect(address).toHaveCount(0);
		await expect(field(scope).locator("a")).toHaveText("docs");
		await expect(markdown(scope)).toHaveText("see the [docs](https://example.com/docs_v2) now");
		// The field has the focus and the selection back: typing goes on in it.
		await expect(field(scope)).toBeFocused();
	});

	test("an address pasted over a selection makes the link directly", async ({ page }) => {
		const scope = await rich(page);
		await page.keyboard.type("the docs");
		for (let i = 0; i < "docs".length; i++) await page.keyboard.press("Shift+ArrowLeft");
		await paste(field(scope), { "text/plain": "https://example.com/a_b" });
		await expect(markdown(scope)).toHaveText("the [docs](https://example.com/a_b)");
	});

	test("the toolbar formats the selection and keeps the selection", async ({ page }) => {
		const scope = await rich(page, "message");
		await field(scope).click();
		await page.keyboard.press(`${mod}+a`);
		await page.keyboard.press("Delete");
		await page.keyboard.type("make this bold");
		for (let i = 0; i < "this bold".length; i++) await page.keyboard.press("Shift+ArrowLeft");
		const toolbar = scope.getByRole("toolbar", { name: "Formatting" });
		await toolbar.getByRole("button", { name: "Bold" }).click();
		await expect(markdown(scope)).toHaveText("make **this bold**");
		await toolbar.getByRole("button", { name: "Italic" }).click();
		await expect(markdown(scope)).toHaveText("make ***this bold***");
		await toolbar.getByRole("button", { name: "Bulleted list" }).click();
		await expect(markdown(scope)).toHaveText("- make ***this bold***");
		await toolbar.getByRole("button", { name: "Bulleted list" }).click();
		await expect(markdown(scope)).toHaveText("make ***this bold***");
		await toolbar.getByRole("button", { name: "Code block" }).click();
		await expect(field(scope).locator("pre")).toBeVisible();
		await toolbar.getByRole("button", { name: "Code block" }).click();
		await expect(field(scope).locator("pre")).toHaveCount(0);
		// A code block holds no marks, so they are gone when it turns back into a paragraph.
		await expect(markdown(scope)).toHaveText("make this bold");
	});

	test("the keys: bold, italic, code, strikethrough and the code block", async ({ page }) => {
		const scope = await rich(page);
		await page.keyboard.type("word");
		await page.keyboard.press(`${mod}+a`);
		for (const [keys, written] of [
			[`${mod}+b`, "**word**"],
			[`${mod}+i`, "*word*"],
			[`${mod}+e`, "`word`"],
			[`${mod}+Shift+x`, "~~word~~"],
		] as const) {
			await page.keyboard.press(keys);
			await expect(markdown(scope)).toHaveText(written);
			await page.keyboard.press(keys);
			await expect(markdown(scope)).toHaveText("word");
		}
		await page.keyboard.press(`${mod}+Alt+c`);
		await expect(field(scope).locator("pre")).toBeVisible();
		await expect(markdown(scope)).toHaveText("```\nword\n```");
	});

	test("a draft set from outside is shown, and what the person typed is kept", async ({ page }) => {
		const scope = await rich(page, "message");
		await expect(field(scope).locator("h2")).toHaveText("Plan for #812");
		await expect(field(scope).locator("li")).toHaveCount(2);
		await expect(markdown(scope)).toContainText("Q&A at 3 * 4.");
	});

	test("the disabled field takes no typing", async ({ page }) => {
		await open(page);
		const scope = specimen(page, "disabled");
		await expect(frame(scope)).toHaveAttribute("data-implementation", "rich");
		await expect(field(scope)).toHaveAttribute("aria-disabled", "true");
		await expect(field(scope)).toHaveAttribute("contenteditable", "false");
	});

	test("the editable element is a labelled textbox", async ({ page }) => {
		const scope = await rich(page);
		await expect(field(scope)).toHaveAttribute("aria-multiline", "true");
		await expect(field(scope)).toHaveAttribute("aria-placeholder", "Message the thread");
		await expect(scope.getByRole("toolbar", { name: "Formatting" })).toBeVisible();
	});
});

test.describe("the textarea", () => {
	test("is what the field is until the rich one is wanted, and `↵` and `⇧↵` work in it", async ({
		page,
	}) => {
		await open(page);
		const scope = specimen(page, "textarea");
		await expect(frame(scope)).toHaveAttribute("data-implementation", "textarea");
		await field(scope).fill("- one");
		await field(scope).press("Shift+Enter");
		await expect(field(scope)).toHaveValue("- one\n- ");
		await field(scope).type("two");
		await field(scope).press("Shift+Enter");
		await field(scope).press("Shift+Enter");
		await expect(field(scope)).toHaveValue("- one\n- two\n");
		await field(scope).press(`${mod}+b`);
		await field(scope).type("x");
		await expect(markdown(scope)).toContainText("- one\n- two\n**x**");
		await field(scope).press("Enter");
		await expect(sent(scope)).toHaveCount(1);
		await expect(field(scope)).toHaveValue("");
	});

	test("an open fence takes `↵` in it too", async ({ page }) => {
		await open(page);
		const scope = specimen(page, "textarea");
		await field(scope).fill("```go");
		await field(scope).press("Enter");
		await field(scope).type("x := 1");
		await expect(sent(scope)).toHaveCount(0);
		await expect(field(scope)).toHaveValue("```go\nx := 1");
		await field(scope).press(`${mod}+Enter`);
		await expect(sent(scope)).toHaveCount(1);
	});

	test("the toolbar inserts Markdown around the selection", async ({ page }) => {
		await open(page);
		const scope = specimen(page, "textarea");
		await field(scope).fill("one two");
		await field(scope).evaluate((element: HTMLTextAreaElement) => element.setSelectionRange(4, 7));
		await scope.getByRole("button", { name: "Italic" }).click();
		await expect(field(scope)).toHaveValue("one *two*");
		await scope.getByRole("button", { name: "Link" }).click();
		await expect(field(scope)).toHaveValue("one *[two]()*");
	});

	test("reports the text before the caret, for the suggestions", async ({ page }) => {
		await open(page);
		const scope = specimen(page, "textarea");
		await field(scope).fill("");
		await page.keyboard.type("hi @an");
		await expect(scope.locator('[data-readout="caret"]')).toHaveText("▸ hi @an");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.type("/gate");
		await expect(scope.locator('[data-readout="caret"]')).toHaveText("/gate");
	});
});

test.describe("an IME composition", () => {
	for (const state of ["empty", "textarea"]) {
		test(`owns its keys: \`↵\` confirms it and sends nothing, in the ${state === "empty" ? "rich field" : "textarea"}`, async ({
			page,
		}) => {
			await open(page);
			const scope = specimen(page, state);
			if (state === "empty")
				await expect(frame(scope)).toHaveAttribute("data-implementation", "rich");
			await field(scope).fill("");
			const client = await page.context().newCDPSession(page);
			await client.send("Input.imeSetComposition", {
				text: "にほん",
				selectionStart: 3,
				selectionEnd: 3,
			});
			await page.keyboard.press("Enter");
			await nextFrames(page, 5);
			await expect(sent(scope)).toHaveCount(0);
			// Confirmed, the text is in and a second `↵` sends it.
			await client.send("Input.insertText", { text: "にほん" });
			await expect(markdown(scope)).toContainText("にほん");
			await page.keyboard.press("Enter");
			await expect(sent(scope)).toHaveCount(1);
		});
	}
});

test.describe("the handle", () => {
	for (const state of ["empty", "textarea"]) {
		test(`completes a mention and formats the selection, in the ${state === "empty" ? "rich field" : "textarea"}`, async ({
			page,
		}) => {
			await open(page);
			const scope = specimen(page, state);
			if (state === "empty")
				await expect(frame(scope)).toHaveAttribute("data-implementation", "rich");
			await field(scope).fill("");
			await page.keyboard.type("hi @an");
			await scope.getByRole("button", { name: "Complete @an as @anna" }).click();
			await expect(markdown(scope)).toHaveText("hi @anna");
			await expect(scope.locator('[data-readout="caret"]')).toHaveText("▸ hi @anna");
			await page.keyboard.type("now");
			for (let i = 0; i < "now".length; i++) await page.keyboard.press("Shift+ArrowLeft");
			await scope.getByRole("button", { name: "Bold, through the handle" }).click();
			await expect(markdown(scope)).toHaveText("hi @anna **now**");
		});
	}
});

test.describe("the swap", () => {
	test("waits while someone is typing, and happens on the blur", async ({ page }) => {
		// Hold the rich field's chunk back until the test lets it go.
		let release: () => void = () => undefined;
		const held = new Promise<void>((resolve) => {
			release = resolve;
		});
		await page.route(/markdown-editor-rich-.*\.js/, async (route) => {
			await held;
			await route.continue();
		});
		await open(page);
		const scope = specimen(page, "message");
		await expect(frame(scope)).toHaveAttribute("data-implementation", "textarea");
		await field(scope).click();
		await field(scope).evaluate((element: HTMLTextAreaElement) =>
			element.setSelectionRange(element.value.length, element.value.length),
		);
		await page.keyboard.type(" and more");
		release();
		await page.waitForResponse(/markdown-editor-rich-.*\.js/);
		await nextFrames(page, 20);
		// Typing started before the chunk came: the field stays what it is, with the caret where it was.
		await expect(frame(scope)).toHaveAttribute("data-implementation", "textarea");
		await expect(field(scope)).toBeFocused();
		await page.keyboard.type("!");
		await expect(markdown(scope)).toContainText("Q&A at 3 * 4. and more!");
		// Out of the field, it swaps, and nothing typed is lost.
		await page.locator("h1, h2").first().click();
		await expect(frame(scope)).toHaveAttribute("data-implementation", "rich");
		await expect(markdown(scope)).toContainText("Q&A at 3 * 4. and more!");
	});

	test("an empty field is swapped even while it has the focus, and keeps it", async ({ page }) => {
		let release: () => void = () => undefined;
		const held = new Promise<void>((resolve) => {
			release = resolve;
		});
		await page.route(/markdown-editor-rich-.*\.js/, async (route) => {
			await held;
			await route.continue();
		});
		await open(page);
		const scope = specimen(page, "empty");
		await field(scope).click();
		release();
		await expect(frame(scope)).toHaveAttribute("data-implementation", "rich");
		await expect(field(scope)).toBeFocused();
		await page.keyboard.type("typed after the swap");
		await expect(markdown(scope)).toHaveText("typed after the swap");
	});

	test("if the chunk fails to load the textarea stays and works", async ({ page }) => {
		await page.route(/markdown-editor-rich-.*\.js/, (route) => route.abort());
		await open(page);
		const scope = specimen(page, "empty");
		await nextFrames(page, 30);
		await expect(frame(scope)).toHaveAttribute("data-implementation", "textarea");
		await field(scope).fill("still works");
		await field(scope).press("Enter");
		await expect(sent(scope)).toHaveText(["still works"]);
	});
});
