// The composer on the Markdown editor (ADR-0040, #820 PR 2), on its rich field: what the composer did on a textarea it still
// does (`↵` sends, `⇧↵` continues, `@` and `/` suggest, drafts per thread, Send later, answers), and what the editor adds
// (formatting by key, toolbar and ⌘K, a list, a code block and a link going out as the Markdown that was typed). The other
// specs run the composer on the textarea (see fixtures.ts); this one waits for the rich field and works on it.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockCommands,
	mockLiveEventStream,
	mockPost,
	mockRunCommand,
	mockServerInfo,
	mockSession,
	mockThread,
	mockUsers,
	starSpaces,
	thread,
	user,
} from "./hub-mocks";
import { mockScheduledHub } from "./scheduled-mocks";
import { screenshotPath } from "./screenshots";
import { inEachTheme } from "./themes";

type Command = components["schemas"]["Command"];

test.use({ richEditor: true, timezoneId: "Europe/Amsterdam", locale: "en-US" });

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Starting on the deploy plan.",
	"2026-12-01T10:05:00Z",
);
const other = message(
	"msg_other",
	"msg_other",
	annasAgent,
	"A second thread.",
	"2026-12-01T10:06:00Z",
);
const gate: Command = {
	extension_id: "acme-flow",
	extension_name: "Acme flow",
	source: "linked",
	id: "gate",
	kind: "prompt",
	title: "Is this needed?",
	description: "Asks whether a ticket still needs doing.",
	effects: "read",
	args: [{ id: "ticket", title: "Ticket", type: "integer", required: true }],
};

const mod = process.platform === "darwin" ? "Meta" : "Control";
const frame = (page: Page) => page.locator("[data-markdown-editor]");
const composer = (page: Page) => page.getByRole("combobox", { name: "Reply in thread" });
const suggestions = (page: Page) =>
	page.getByRole("listbox", { name: "People and agents" }).getByRole("option");
const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });

async function setup(page: Page) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await starSpaces(page, dev.id);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [
		thread(root, 0, root.created_at),
		thread(other, 0, other.created_at),
	]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	await mockThread(page, thread(other, 0, other.created_at), [other]);
	await mockUsers(page, [user(anna), user(bob)]);
	await mockCommands(page, [gate]);
	const posts = await mockPost(page, "/v1/threads/msg_root/replies", ({ body }) =>
		message("msg_new", "msg_root", anna, body, "2026-12-01T10:08:00Z"),
	);
	return { stream, posts };
}

/** The thread, once its composer is the rich field (the chunk has loaded and the empty field swapped). */
async function open(page: Page, id = "msg_root") {
	await page.goto(`/channels/dev/threads/${id}`);
	await expect(frame(page)).toHaveAttribute("data-implementation", "rich");
	await expect(composer(page)).toBeVisible();
}

const bodyOf = (posts: { postDataJSON(): unknown }[], index = 0) =>
	(posts[index]?.postDataJSON() as { body: string } | undefined)?.body;

test("`↵` sends what was typed as the Markdown it is, and the field is empty again", async ({
	page,
}) => {
	const { posts } = await setup(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("Plan: **ship** it, see `deploy_plan.md` and #812");
	await expect(composer(page).locator("strong")).toHaveText("ship");
	await expect(composer(page).locator("code")).toHaveText("deploy_plan.md");
	await page.keyboard.press("Enter");

	await expect.poll(() => posts.length).toBe(1);
	expect(bodyOf(posts)).toBe("Plan: **ship** it, see `deploy_plan.md` and #812");
	await expect(composer(page)).toHaveText("");
	await expect(composer(page)).toBeFocused();
});

test("`⇧↵` continues in a new paragraph and does not send; the button sends the same", async ({
	page,
}) => {
	const { posts } = await setup(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("first");
	await page.keyboard.press("Shift+Enter");
	await page.keyboard.type("second");
	expect(posts).toHaveLength(0);
	await expect(composer(page).locator("p")).toHaveText(["first", "second"]);
	await page.getByRole("button", { name: "Send", exact: true }).click();

	await expect.poll(() => posts.length).toBe(1);
	expect(bodyOf(posts)).toBe("first\n\nsecond");
});

test("`@` suggests people and agents: the arrows move, `↵` completes, `Esc` closes, and nothing is sent meanwhile", async ({
	page,
}) => {
	const { posts } = await setup(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("ping @bo");
	await expect(composer(page)).toHaveAttribute("aria-expanded", "true");
	await expect(suggestions(page)).toHaveText([/^@bob\s*Bob$/, /^@bob\/agent\s*Bob's agent$/]);
	await page.keyboard.press("ArrowDown");
	await expect(suggestions(page).filter({ hasText: "@bob/agent" })).toHaveAttribute(
		"aria-selected",
		"true",
	);
	await page.keyboard.press("Enter");
	await expect(composer(page)).toHaveText("ping @bob/agent ");
	await expect(suggestions(page)).toHaveCount(0);
	expect(posts).toHaveLength(0);

	await page.keyboard.type("@an");
	await expect(suggestions(page)).toHaveText([/^@anna\s*Anna$/, /^@anna\/agent\s*Anna's agent$/]);
	await page.keyboard.press("Escape");
	await expect(suggestions(page)).toHaveCount(0);
	await expect(composer(page)).toHaveText("ping @bob/agent @an");
	await expect(composer(page)).toHaveAttribute("aria-expanded", "false");

	await page.keyboard.press("Enter");
	await expect.poll(() => posts.length).toBe(1);
	expect(bodyOf(posts)).toBe("ping @bob/agent @an");
});

test("a suggestion picked with the mouse completes the mention and keeps the caret in the field", async ({
	page,
}) => {
	await setup(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("ask @bo");
	await suggestions(page).getByText("@bob", { exact: true }).click();
	await expect(composer(page)).toHaveText("ask @bob ");
	await page.keyboard.type("now");
	await expect(composer(page)).toHaveText("ask @bob now");
});

test("`/` offers your commands only at the start of the first block; `/gate 430` runs one instead of posting", async ({
	page,
}) => {
	const { posts } = await setup(page);
	const asked = await mockRunCommand(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("hello");
	await page.keyboard.press("Shift+Enter");
	await page.keyboard.type("/");
	await expect(suggestions(page)).toHaveCount(0);
	await page.keyboard.press(`${mod}+a`);
	await page.keyboard.press("Backspace");

	await page.keyboard.type("/ga");
	await expect(suggestions(page)).toHaveText([/^\/gate\s*Is this needed\?$/]);
	await page.keyboard.press("Enter");
	await expect(composer(page)).toHaveText("/gate ");
	await page.keyboard.type("430");
	await page.keyboard.press("Enter");

	await expect.poll(() => asked.length).toBe(1);
	expect(asked[0]).toMatchObject({
		command: "gate",
		body: { thread: "msg_root", args: { ticket: "430" } },
	});
	expect(posts).toHaveLength(0);
	await expect(composer(page)).toHaveText("");
});

test("a draft is kept per thread, as Markdown, and comes back after a reload", async ({ page }) => {
	await setup(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("half **written**");
	await expect(composer(page).locator("strong")).toHaveText("written");

	// Another thread has its own, empty, draft.
	await open(page, "msg_other");
	await expect(composer(page)).toHaveText("");
	await page.keyboard.type("elsewhere");

	await open(page);
	await expect(composer(page)).toHaveText("half written");
	await expect(composer(page).locator("strong")).toHaveText("written");
	await page.reload();
	await expect(frame(page)).toHaveAttribute("data-implementation", "rich");
	await expect(composer(page).locator("strong")).toHaveText("written");
	const stored = await page.evaluate(() =>
		Object.values(sessionStorage).concat(Object.values(localStorage)),
	);
	expect(stored).toContain("half **written**");
});

test("Send later: `⌘⇧↵` opens the picker and sends nothing; scheduling it sends the Markdown with its time", async ({
	page,
}) => {
	await page.clock.install({ time: new Date("2026-12-16T10:30:00+01:00") });
	const { stream, posts } = await setup(page);
	const hub = await mockScheduledHub(page, stream);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("Restart the **swarm** later");
	await page.keyboard.press(`${mod}+Shift+Enter`);
	const picker = page.getByRole("dialog", { name: "Send later" });
	await expect(picker).toBeVisible();
	expect(posts).toHaveLength(0);
	await picker.getByRole("button", { name: "In 3 hours" }).click();
	await picker.getByRole("button", { name: "Schedule" }).click();

	await expect(picker).toBeHidden();
	await expect(composer(page)).toHaveText("");
	expect(posts).toHaveLength(0);
	expect(hub.scheduled).toHaveLength(1);
	expect(hub.scheduled[0]?.postDataJSON()).toEqual({
		body: "Restart the **swarm** later",
		send_at: "2026-12-16T12:30:00.000Z",
	});
});

test("`⌘↵` sends from anywhere, an open code block takes `↵` and `⇧↵` leaves it", async ({
	page,
}) => {
	const { posts } = await setup(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("```go ");
	await expect(composer(page).locator("pre")).toBeVisible();
	await page.keyboard.type("a := 1");
	await page.keyboard.press("Enter");
	await page.keyboard.type("b := 2");
	expect(posts).toHaveLength(0);
	await page.keyboard.press("Shift+Enter");
	await page.keyboard.type("done");
	await page.keyboard.press(`${mod}+Enter`);

	await expect.poll(() => posts.length).toBe(1);
	expect(bodyOf(posts)).toBe("```go\na := 1\nb := 2\n```\n\ndone");
});

test("a list, a code block and a link made with the toolbar go out as the Markdown they are", async ({
	page,
}) => {
	const { posts } = await setup(page);
	await open(page);
	const toolbar = page.getByRole("toolbar", { name: "Formatting" });

	await composer(page).click();
	await toolbar.getByRole("button", { name: "Bulleted list" }).click();
	await page.keyboard.type("first");
	await page.keyboard.press("Shift+Enter");
	await page.keyboard.type("second");
	await page.keyboard.press("Shift+Enter");
	await page.keyboard.press("Shift+Enter");
	await expect(composer(page).locator("ul > li")).toHaveText(["first", "second"]);

	await toolbar.getByRole("button", { name: "Code block" }).click();
	await page.keyboard.type("go test ./...");
	await page.keyboard.press("Shift+Enter");

	await page.keyboard.type("the docs");
	for (let i = 0; i < "the docs".length; i++) await page.keyboard.press("Shift+ArrowLeft");
	await page.keyboard.press(`${mod}+Shift+k`);
	const bar = page.getByRole("textbox", { name: "Link address" });
	await bar.fill("https://example.com/docs");
	await bar.press("Enter");
	await expect(composer(page).locator("a")).toHaveAttribute("href", "https://example.com/docs");

	await composer(page).press("Enter");
	await expect.poll(() => posts.length).toBe(1);
	expect(bodyOf(posts)).toBe(
		"- first\n- second\n\n```\ngo test ./...\n```\n\n[the docs](https://example.com/docs)",
	);
});

test("a secret-shaped value goes out exactly as typed: no backslash in a token (ADR-0012)", async ({
	page,
}) => {
	const { posts } = await setup(page);
	await open(page);
	// Built from pieces: the shapes of `secretguard/rules.go`, never a real credential.
	const hub = ["hub", "t_"].join("");
	const hubToken = `${hub}${"aB3_x".repeat(8)}aB3`;
	const gh = ["gh", "p_"].join("");
	const ghToken = `${gh}${"Ab1_".repeat(9)}`;
	const text = `token ${hubToken} and ${ghToken} in snake_case_name and src/a_b/c_d.go:12`;

	await composer(page).click();
	await page.keyboard.type(text);
	await page.keyboard.press("Enter");

	await expect.poll(() => posts.length).toBe(1);
	expect(bodyOf(posts)).toBe(text);
	expect(bodyOf(posts)).not.toContain("\\");
});

test("keys and ⌘K format the selection through one command: bold, a list, and the command centre's Bold", async ({
	page,
}) => {
	const { posts } = await setup(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("word");
	await page.keyboard.press(`${mod}+a`);
	await page.keyboard.press(`${mod}+b`);
	await expect(composer(page).locator("strong")).toHaveText("word");
	await page.keyboard.press(`${mod}+b`);
	await expect(composer(page).locator("strong")).toHaveCount(0);

	// The command centre lists the format actions of the composer and runs the same command.
	await page.keyboard.press(`${mod}+k`);
	const search = palette(page).getByRole("combobox", { name: "Search actions and places" });
	await expect(search).toBeFocused();
	await search.fill("Bold");
	await expect(palette(page).getByRole("option", { name: /^Bold/ })).toBeVisible();
	await page.keyboard.press("Enter");
	await expect(palette(page)).toBeHidden();
	await expect(composer(page).locator("strong")).toHaveText("word");

	await composer(page).click();
	await page.keyboard.press(`${mod}+a`);
	await page.keyboard.press("Backspace");
	await page.keyboard.type("one");
	await page.keyboard.press(`${mod}+Alt+l`);
	await expect(composer(page).locator("ul > li")).toHaveText(["one"]);
	await page.keyboard.press("Enter");
	await expect.poll(() => posts.length).toBe(1);
	expect(bodyOf(posts)).toBe("- one");
});

test("Mention someone (⌘K) starts a mention in the field and puts the caret there", async ({
	page,
}) => {
	await setup(page);
	await open(page);

	await page.keyboard.press(`${mod}+k`);
	const search = palette(page).getByRole("combobox", { name: "Search actions and places" });
	await search.fill("Mention someone");
	await page.keyboard.press("Enter");
	await expect(palette(page)).toBeHidden();

	await expect(composer(page)).toHaveText("@");
	await expect(composer(page)).toBeFocused();
	await expect(composer(page)).toHaveAttribute("aria-expanded", "true");
	await expect(suggestions(page)).toHaveText([
		/^@anna\s*Anna$/,
		/^@anna\/agent\s*Anna's agent$/,
		/^@bob\s*Bob$/,
		/^@bob\/agent\s*Bob's agent$/,
	]);
});

test("? lists the format keys of the composer, with the keys each one has", async ({ page }) => {
	await setup(page);
	await open(page);

	// Out of the field, `?` is the help (typing it in the field is a `?`).
	await expect(composer(page)).not.toBeFocused();
	await page.keyboard.press("?");
	const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
	await expect(help).toBeVisible();
	const section = help.getByRole("region", { name: "Composer" });
	for (const [name, keys] of [
		["Bold", ["B"]],
		["Italic", ["I"]],
		["Inline code", ["E"]],
		["Strikethrough", ["X"]],
		["Link", ["K"]],
		["Bulleted list", ["L"]],
		["Numbered list", ["O"]],
		["Block quote", ["Q"]],
		["Code block", ["C"]],
	] as const) {
		const row = section.getByRole("listitem").filter({ hasText: new RegExp(`^${name}`) });
		await expect(row).toBeVisible();
		await expect(row.locator("kbd").last()).toHaveText(new RegExp(`${keys[0]}$`));
	}
});

test("the field grows with what is written to about twelve lines, then scrolls", async ({
	page,
}) => {
	await setup(page);
	await open(page);
	const height = async () => (await frame(page).boundingBox())?.height ?? 0;

	await composer(page).click();
	const empty = await height();
	for (let line = 1; line <= 30; line++) {
		await page.keyboard.type(`line ${line}`);
		await page.keyboard.press("Shift+Enter");
		if (line === 5) expect(await height()).toBeGreaterThan(empty);
	}
	const full = await height();
	expect(full).toBeGreaterThan(empty);
	// Twelve lines of 14px text with its padding and the toolbar: well under thirty lines' worth.
	expect(full).toBeLessThan(12 * 30 + 80);
	await page.keyboard.type("last");
	await expect(composer(page)).toBeInViewport();
	expect(await height()).toBe(full);
});

// The textarea is what the composer is first, and what it stays when the chunk does not load: the same keys, the same actions.
test.describe("on the textarea (the chunk did not load)", () => {
	test.use({ richEditor: false });

	test("the format keys insert the syntax, `⌘⌥L` makes a list and `⌘⇧↵` is Send later, not send", async ({
		page,
	}) => {
		const { posts } = await setup(page);
		await page.goto("/channels/dev/threads/msg_root");
		await expect(frame(page)).toHaveAttribute("data-implementation", "textarea");

		await composer(page).fill("word");
		await composer(page).press(`${mod}+a`);
		await composer(page).press(`${mod}+b`);
		await expect(composer(page)).toHaveValue("**word**");
		await composer(page).press(`${mod}+a`);
		await composer(page).press("Backspace");
		await composer(page).fill("item");
		await composer(page).press(`${mod}+Alt+l`);
		await expect(composer(page)).toHaveValue("- item");

		await composer(page).press(`${mod}+Shift+Enter`);
		await expect(page.getByRole("dialog", { name: "Send later" })).toBeVisible();
		expect(posts).toHaveLength(0);
		await page.keyboard.press("Escape");
		await composer(page).press("Enter");
		await expect.poll(() => posts.length).toBe(1);
		expect(bodyOf(posts)).toBe("- item");
	});
});

test("a text over the message limit isn't sent: the composer says so before you send it, and the text stays", async ({
	page,
}) => {
	const { posts } = await setup(page);
	await open(page);
	const send = page.getByRole("button", { name: "Send", exact: true });
	const tooLong = page.getByRole("alert").filter({ hasText: "Too long to send" });

	await composer(page).click();
	await page.keyboard.insertText("a".repeat(40_000));
	await expect(send).toBeEnabled();
	await expect(tooLong).toHaveCount(0);
	await page.keyboard.type("bc");
	await expect(tooLong).toHaveText(
		"Too long to send: a message holds up to 40,000 characters. Shorten it, or send it in parts.",
	);
	await expect(page.getByText("2 over", { exact: true })).toBeVisible();
	await expect(composer(page)).toHaveAttribute("aria-invalid", "true");
	await expect(send).toBeDisabled();
	await inEachTheme(page, (theme) =>
		page.screenshot({ path: screenshotPath(`885-composer-too-long-${theme}.png`) }),
	);
	await page.keyboard.press("Enter");
	await expect(composer(page)).toHaveText(`${"a".repeat(40_000)}bc`);
	expect(posts).toHaveLength(0);

	await page.keyboard.press("Backspace");
	await page.keyboard.press("Backspace");
	await expect(tooLong).toHaveCount(0);
	await page.keyboard.press("Enter");
	await expect.poll(() => posts.length).toBe(1);
	expect(bodyOf(posts)).toBe("a".repeat(40_000));
});

test("the composer in light, dark and high contrast: the field, its toolbar and the suggestions", async ({
	page,
}) => {
	await setup(page);
	await open(page);

	await composer(page).click();
	await page.keyboard.type("**Plan** for #812, ask @bo");
	await expect(suggestions(page)).toHaveCount(2);
	await inEachTheme(page, (theme) =>
		page.screenshot({ path: screenshotPath(`820-composer-${theme}.png`) }),
	);
});

test.describe("on a phone", () => {
	test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });

	test("the toolbar sits below the field with 44px buttons, and Send is reachable without `↵`", async ({
		page,
	}) => {
		const { posts } = await setup(page);
		await open(page);

		await composer(page).click();
		await page.keyboard.type("on a phone");
		const toolbar = page.getByRole("toolbar", { name: "Formatting" });
		const field = await composer(page).boundingBox();
		const bar = await toolbar.boundingBox();
		expect((bar?.y ?? 0) > (field?.y ?? 0)).toBe(true);
		for (const name of ["Bold", "Bulleted list", "New paragraph"]) {
			const box = await toolbar.getByRole("button", { name }).boundingBox();
			expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
		}
		await toolbar.getByRole("button", { name: "New paragraph" }).tap();
		await page.keyboard.type("and a second paragraph");
		await page.screenshot({ path: screenshotPath("820-composer-phone.png") });
		await page.getByRole("button", { name: "Send", exact: true }).tap();

		await expect.poll(() => posts.length).toBe(1);
		expect(bodyOf(posts)).toBe("on a phone\n\nand a second paragraph");
	});
});
