// A channel is a list of threads (#769): no composer, and a New thread button (and `C`) that opens a form in a dialog: a title
// (the first line of the thread), a first message or a command, the repo, and "Ask my agent". Starting it posts the message
// (`post_message`) or runs the command in a new thread of the channel (`run_command` with `space`), and the thread opens.
// A command of `⌘K` while a channel is open (no thread) opens the form with the command filled in.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockCommands,
	mockListRepos,
	mockLiveEventStream,
	mockPost,
	mockRunCommand,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

type Command = components["schemas"]["Command"];

const webApp = "github.com/acme/web-app";
const dev = { ...channel("dev", "Building the hub with the hub"), repo: webApp };
const root = message(
	"msg_root",
	"msg_root",
	anna,
	"The billing UI needs a retry.",
	"2026-12-01T10:05:00Z",
);
const started = message(
	"msg_new",
	"msg_new",
	anna,
	"Retry queue: two retries finish together",
	"2026-12-01T11:00:00Z",
);

const standup: Command = {
	extension_id: "hub",
	extension_name: "Hub",
	source: "hub",
	id: "standup",
	kind: "prompt",
	title: "Write my standup",
	description: "Three lines for the team channel.",
	effects: "write",
	args: [],
	prompt: "Write the standup.",
};
const gate: Command = {
	extension_id: "acme-flow",
	extension_name: "Acme flow",
	source: "linked",
	id: "gate",
	kind: "prompt",
	title: "Is this needed?",
	description: "Asks whether a ticket still needs doing.",
	effects: "read",
	args: [
		{
			id: "ticket",
			title: "Ticket",
			description: "The ticket number",
			type: "integer",
			required: true,
		},
		{
			id: "depth",
			title: "Depth",
			type: "choice",
			required: false,
			default: "short",
			options: ["short", "long"],
		},
	],
};

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
const dialog = (page: Page) => page.getByRole("dialog", { name: "New thread" });
const form = (page: Page) => page.getByRole("form", { name: "New thread in #dev" });
const titleField = (page: Page) => form(page).getByRole("textbox", { name: "Title" });
const start = (page: Page) => form(page).getByRole("button", { name: /^Start/ });

async function openPalette(page: Page) {
	await page.keyboard.press("Control+k");
	await expect(
		palette(page).getByRole("combobox", { name: "Search actions and places" }),
	).toBeFocused();
}

async function setup(page: Page, threads = [thread(root, 0, root.created_at)]) {
	await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, threads);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	await mockThread(page, thread(started, 0, started.created_at), [started]);
	// What a command started in a new thread opens (the mock of `run_command` names it).
	const startedByCommand = { ...started, id: "msg_started", thread_id: "msg_started" };
	await mockThread(page, thread(startedByCommand, 0, started.created_at), [startedByCommand]);
	await mockCommands(page, [gate, standup]);
	await mockListRepos(page, [webApp, "github.com/acme/api"]);
}

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
});

test("a channel has no composer: its threads, and New thread in the header", async ({ page }) => {
	await setup(page);
	await page.goto("/channels/dev");

	await expect(page.getByRole("heading", { level: 1, name: "#dev" })).toBeVisible();
	await expect(page.getByRole("list", { name: "Messages" })).toContainText(
		"The billing UI needs a retry.",
	);
	await expect(page.getByRole("combobox", { name: "Message #dev" })).toHaveCount(0);
	await expect(page.getByRole("textbox")).toHaveCount(0);
	await expect(page.getByRole("button", { name: "New thread" })).toBeVisible();
});

test("an empty channel says how to start a thread", async ({ page }) => {
	await setup(page, []);
	await page.goto("/channels/dev");
	await expect(
		page.getByText("No threads yet. Start the first one with New thread."),
	).toBeVisible();
});

test("the button and C open the form with the focus in Title; Esc closes it and the focus goes back", async ({
	page,
}) => {
	await setup(page);
	await page.goto("/channels/dev");
	const button = page.getByRole("button", { name: "New thread" });

	await button.click();
	await expect(dialog(page)).toBeVisible();
	await expect(titleField(page)).toBeFocused();
	// The page behind a modal is out of the accessibility tree: the button says it is expanded all the same.
	await expect(page.locator('[data-testid="new-thread-button"]:visible')).toHaveAttribute(
		"aria-expanded",
		"true",
	);
	await page.keyboard.press("Escape");
	await expect(dialog(page)).toHaveCount(0);
	await expect(button).toBeFocused();

	// The key, from the list (not while typing in a field).
	await page.keyboard.press("c");
	await expect(dialog(page)).toBeVisible();
	await expect(titleField(page)).toBeFocused();
});

test("a thread starts from a title and a message, in the channel's repo, and opens", async ({
	page,
}) => {
	await setup(page);
	const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) => ({
		...started,
		body: body.body,
	}));
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await expect(form(page).getByRole("button", { name: /^Repo/ })).toContainText("acme/web-app");

	await titleField(page).fill("Retry queue: two retries finish together");
	await form(page)
		.getByRole("textbox", { name: /First message/ })
		.fill("Can you look at `queue.ts`?");
	await start(page).click();

	await expect.poll(() => posted.length).toBe(1);
	// The title is the first line of the root, the message under it; the channel's own repo is not sent.
	expect(posted[0]?.postDataJSON()).toEqual({
		body: "Retry queue: two retries finish together\n\nCan you look at `queue.ts`?",
	});
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_new$/);
	await expect(dialog(page)).toHaveCount(0);
});

test("Ask my agent mentions your agent under the message; a title alone is a message of one line", async ({
	page,
}) => {
	await setup(page);
	const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) => ({
		...started,
		body: body.body,
	}));
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await titleField(page).fill("Look at the invoices endpoint");
	await form(page).getByRole("switch").click();
	await titleField(page).press("Enter");

	await expect.poll(() => posted.length).toBe(1);
	expect(posted[0]?.postDataJSON()).toEqual({
		body: "Look at the invoices endpoint\n\n@anna/agent",
	});
});

test("⌘↵ starts the thread from the message", async ({ page }) => {
	await setup(page);
	const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) => ({
		...started,
		body: body.body,
	}));
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await titleField(page).fill("Retry queue");
	const text = form(page).getByRole("textbox", { name: /First message/ });
	await text.fill("Two retries.");
	await text.press("ControlOrMeta+Enter");
	await expect.poll(() => posted.length).toBe(1);
});

test("a title is required: the form says so on the field and posts nothing", async ({ page }) => {
	await setup(page);
	const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) => ({
		...started,
		body: body.body,
	}));
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await form(page)
		.getByRole("textbox", { name: /First message/ })
		.fill("No title");
	await start(page).click();

	await expect(form(page).getByRole("alert")).toContainText("Give the thread a title");
	await expect(titleField(page)).toHaveAttribute("aria-invalid", "true");
	expect(posted).toHaveLength(0);
	await titleField(page).fill("Now a title");
	await expect(form(page).getByRole("alert")).toHaveCount(0);
});

test("a refusal stays in the form with its hint, leaves nothing in the list, and a retry starts the thread", async ({
	page,
}) => {
	await setup(page);
	let refuse = true;
	const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) =>
		refuse
			? {
					problem: {
						type: "about:blank",
						title: "Secret detected",
						status: 422,
						code: "secret_detected",
						hint: "Remove the secret and send again.",
					},
				}
			: { ...started, body: body.body },
	);
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await titleField(page).fill("token here");
	await start(page).click();

	await expect(form(page).getByRole("alert")).toContainText("Remove the secret and send again.");
	await expect(dialog(page)).toBeVisible();
	await expect(titleField(page)).toHaveValue("token here");
	// The message shown on its way is gone from the channel's list, and no notice repeats the form.
	await expect(page.getByRole("list", { name: "Messages", includeHidden: true })).not.toContainText(
		"token here",
	);
	await expect(page.getByRole("status").filter({ hasText: "Secret detected" })).toHaveCount(0);

	refuse = false;
	await titleField(page).fill("a clean title");
	await expect(form(page).getByRole("alert")).toHaveCount(0);
	await start(page).click();
	await expect.poll(() => posted.length).toBe(2);
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_new$/);
});

test("what was typed stays when the form is closed, and goes when a thread started", async ({
	page,
}) => {
	await setup(page);
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await titleField(page).fill("Half a thought");
	await form(page).getByRole("button", { name: "Cancel" }).click();
	await expect(dialog(page)).toHaveCount(0);

	await page.getByRole("button", { name: "New thread" }).click();
	await expect(titleField(page)).toHaveValue("Half a thought");
});

test("Run a command: its arguments as the argument form has them; the thread starts with the command and opens", async ({
	page,
}) => {
	await setup(page);
	const asked = await mockRunCommand(page);
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await form(page).getByRole("tab", { name: "Run a command" }).click();
	await expect(form(page).getByRole("combobox", { name: "Command" })).toContainText("/gate");

	await form(page)
		.getByRole("textbox", { name: /Ticket/ })
		.fill("430");
	const root = form(page).getByTestId("new-thread-root");
	await expect(root).toContainText("/gate 430");
	await form(page).getByRole("combobox", { name: "Depth" }).click();
	await page.getByRole("option", { name: "long" }).click();
	await expect(root).toContainText("/gate 430 depth=long");
	await titleField(page).fill("Is the retry still needed?");
	await expect(root).toContainText("Is the retry still needed?");
	await start(page).click();

	await expect.poll(() => asked.length).toBe(1);
	expect(asked[0]).toMatchObject({ extension: "acme-flow", command: "gate" });
	expect(asked[0]?.body).toEqual({
		space: "spc_dev",
		title: "Is the retry still needed?",
		args: { ticket: "430", depth: "long" },
	});
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_started$/);
});

test("a command's refusal lands on its argument field, and the form stays", async ({ page }) => {
	await setup(page);
	await mockRunCommand(page, () => ({
		problem: {
			type: "about:blank",
			title: "Invalid argument",
			status: 422,
			code: "invalid_argument",
			hint: "Fix the value and run the command again.",
			errors: [{ field: "/args/ticket", code: "invalid_argument", detail: "no such ticket" }],
		},
	}));
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await form(page).getByRole("tab", { name: "Run a command" }).click();
	await form(page)
		.getByRole("textbox", { name: /Ticket/ })
		.fill("430");
	await start(page).click();

	await expect(form(page).getByRole("textbox", { name: /Ticket/ })).toHaveAttribute(
		"aria-invalid",
		"true",
	);
	await expect(form(page).getByRole("alert")).toContainText("Fix the value");
	await expect(dialog(page)).toBeVisible();
});

test("a command that lacks an argument says so on the field and runs nothing", async ({ page }) => {
	await setup(page);
	const asked = await mockRunCommand(page);
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await form(page).getByRole("tab", { name: "Run a command" }).click();
	await start(page).click();

	await expect(form(page).getByRole("alert")).toContainText("Ticket is required");
	expect(asked).toHaveLength(0);
});

test("⌘K → a command while a channel is open opens the form with the command filled in", async ({
	page,
}) => {
	await setup(page);
	const asked = await mockRunCommand(page);
	await page.goto("/channels/dev");
	await expect(page.getByRole("heading", { level: 1, name: "#dev" })).toBeVisible();
	await openPalette(page);
	await page.keyboard.type("standup");
	await palette(page)
		.getByRole("option", { name: /Write my standup/ })
		.click();

	await expect(palette(page)).toHaveCount(0);
	await expect(dialog(page)).toBeVisible();
	await expect(
		form(page).getByRole("tab", { name: "Run a command", selected: true }),
	).toBeVisible();
	await expect(form(page).getByRole("combobox", { name: "Command" })).toContainText("/standup");
	await expect(form(page).getByTestId("new-thread-root")).toContainText("/standup");
	// Nothing ran yet: the person starts it.
	expect(asked).toHaveLength(0);
	await start(page).click();
	await expect.poll(() => asked.length).toBe(1);
	expect(asked[0]?.body).toEqual({ space: "spc_dev", args: {} });
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_started$/);
});

test("a title that is a command line (/standup) turns the form into that command instead of posting", async ({
	page,
}) => {
	await setup(page);
	const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) => ({
		...started,
		body: body.body,
	}));
	await page.goto("/channels/dev");
	await page.getByRole("button", { name: "New thread" }).click();
	await titleField(page).fill("/gate 430 depth=long");
	await titleField(page).press("Enter");

	await expect(
		form(page).getByRole("tab", { name: "Run a command", selected: true }),
	).toBeVisible();
	await expect(form(page).getByRole("textbox", { name: /Ticket/ })).toHaveValue("430");
	await expect(form(page).getByTestId("new-thread-root")).toContainText("/gate 430 depth=long");
	await expect(titleField(page)).toHaveValue("");
	expect(posted).toHaveLength(0);
});

test("a command with no thread and no channel open still says it needs a thread", async ({
	page,
}) => {
	await setup(page);
	const asked = await mockRunCommand(page);
	await page.goto("/me");
	await expect(page.getByRole("navigation", { name: "Conversations" })).toBeVisible();
	await openPalette(page);
	await page.keyboard.type("standup");
	await palette(page)
		.getByRole("option", { name: /Write my standup/ })
		.click();
	await expect(palette(page).getByRole("form", { name: "Write my standup" })).toBeVisible();
	expect(asked).toHaveLength(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the form in ${theme}: filled, then with a command`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await setup(page);
		await page.goto("/channels/dev");
		await page.getByRole("button", { name: "New thread" }).click();
		await titleField(page).fill("Retry queue: two retries finish together");
		await form(page)
			.getByRole("textbox", { name: /First message/ })
			.fill("The upload queue can finish two retries at the same time.");
		await expect(dialog(page)).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`769-new-thread-${theme}.png`) });

		await form(page).getByRole("tab", { name: "Run a command" }).click();
		await form(page)
			.getByRole("textbox", { name: /Ticket/ })
			.fill("430");
		await page.screenshot({ path: screenshotPath(`769-new-thread-command-${theme}.png`) });
	});
}
