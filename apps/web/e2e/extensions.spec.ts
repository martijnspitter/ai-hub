// Prompt commands from extensions in the web (#668): the Extensions group of the command centre with an argument form, `/id`
// in the composer, the state of an invocation in the thread, and the live catalog.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	directConversation,
	hubEvent,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockCommands,
	mockConversations,
	mockConversationThreads,
	mockInbox,
	mockLiveEventStream,
	mockPost,
	mockRunCommand,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	overviewOf,
	starSpaces,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Command = components["schemas"]["Command"];
type Reference = components["schemas"]["ThreadReference"];

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Starting on the deploy plan.",
	"2026-12-01T10:05:00Z",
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
const standup: Command = {
	extension_id: "acme-flow",
	extension_name: "Acme flow",
	source: "linked",
	id: "standup",
	kind: "prompt",
	title: "Write my standup",
	description: "Three lines for the team channel.",
	effects: "write",
	args: [],
};

async function setup(page: Page) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await starSpaces(page, dev.id);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	await mockCommands(page, [gate, standup]);
	return stream;
}

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });

async function openThread(page: Page) {
	await page.goto("/channels/dev/threads/msg_root");
	await expect(page.getByRole("combobox", { name: "Reply in thread" })).toBeVisible();
}

async function openPalette(page: Page) {
	await page.keyboard.press("Control+k");
	await expect(
		palette(page).getByRole("combobox", { name: "Search actions and places" }),
	).toBeFocused();
}

const invoked = (seq: number, runnerOffline = false) =>
	hubEvent(seq, "command.invoked", "thread:msg_root", {
		invocation_id: "cmi_1",
		user_id: "usr_anna",
		extension_id: "acme-flow",
		command_id: "gate",
		kind: "prompt",
		effects: "read",
		agent_id: "agt_anna",
		invoker_id: "usr_anna",
		thread_id: "msg_root",
		runner_offline: runnerOffline,
		args: { ticket: "430", depth: "short" },
	});

test("⌘K → Is this needed? → the argument form → run: the state, then the agent's answer, appear in the thread", async ({
	page,
}) => {
	const stream = await setup(page);
	const asked = await mockRunCommand(page);
	await openThread(page);

	await openPalette(page);
	await expect(palette(page).getByText("Extensions", { exact: true })).toBeVisible();
	await page.keyboard.type("is this needed");
	await expect(palette(page).getByRole("option", { name: /Is this needed\?/ })).toContainText(
		"/gate · Acme flow",
	);
	await page.keyboard.press("Enter");

	// The form is built from the declared schema: a required number, a choice with its default.
	const form = palette(page).getByRole("form", { name: "Is this needed?" });
	await expect(form.getByText("Asks whether a ticket still needs doing.")).toBeVisible();
	await expect(form.getByText("required")).toBeVisible();
	await expect(form.getByRole("textbox", { name: /Ticket/ })).toBeFocused();
	await expect(form.getByRole("combobox", { name: "Depth" })).toContainText("short");
	await page.screenshot({ path: screenshotPath("668-argument-form.png") });

	// Not runnable yet: it says what is missing, and nothing is sent.
	await form.getByRole("button", { name: "Run" }).click();
	await expect(form.getByRole("alert")).toHaveText("Ticket is required.");
	expect(asked).toHaveLength(0);

	await form.getByRole("textbox", { name: /Ticket/ }).fill("430");
	await form.getByRole("button", { name: "Run" }).click();
	await expect(palette(page)).toBeHidden();
	expect(asked).toEqual([
		{
			extension: "acme-flow",
			command: "gate",
			body: { thread: "msg_root", args: { ticket: "430", depth: "short" } },
		},
	]);

	// The invocation's life arrives as events and shows under the thread's messages.
	const lines = page.getByRole("list", { name: "Commands in this thread" });
	stream.publish(invoked(1));
	await expect(lines).toContainText("/gate is queued for your agent.");
	stream.publish(
		hubEvent(2, "command.started", "thread:msg_root", {
			invocation_id: "cmi_1",
			agent_id: "agt_anna",
			thread_id: "msg_root",
		}),
	);
	await expect(lines).toContainText("/gate is running with your agent.");
	stream.publish(
		hubEvent(3, "command.finished", "thread:msg_root", {
			invocation_id: "cmi_1",
			agent_id: "agt_anna",
			state: "done",
			thread_id: "msg_root",
		}),
		messagePosted(
			4,
			message(
				"msg_answer",
				"msg_root",
				annasAgent,
				"Yes: the ticket is still needed.",
				"2026-12-01T10:07:00Z",
			),
		),
	);
	// Done: the answer is the agent's reply, and the line goes (#752's card will take its place).
	await expect(
		page.getByRole("article").filter({ hasText: "the ticket is still needed" }),
	).toBeVisible();
	await expect(lines).toBeHidden();
});

test("a refusal of the hub lands on the field it is about, with its hint, and the form stays open", async ({
	page,
}) => {
	await setup(page);
	await mockRunCommand(page, () => ({
		problem: {
			type: "about:blank",
			title: "Unprocessable Entity",
			status: 422,
			code: "invalid_argument",
			detail: "the value is not valid: no such ticket",
			hint: "Fix the value and run the command again.",
			errors: [{ field: "/args/ticket", code: "invalid_argument", detail: "no such ticket" }],
		},
	}));
	await openThread(page);
	await openPalette(page);
	await page.keyboard.type("is this needed");
	await expect(palette(page).getByRole("option", { name: /Is this needed\?/ })).toBeVisible();
	await page.keyboard.press("Enter");
	const form = palette(page).getByRole("form", { name: "Is this needed?" });
	await form.getByRole("textbox", { name: /Ticket/ }).fill("999");
	await form.getByRole("button", { name: "Run" }).click();

	await expect(form.getByRole("alert")).toHaveText(
		"the value is not valid: no such ticket Fix the value and run the command again.",
	);
	await expect(form.getByRole("textbox", { name: /Ticket/ })).toHaveAttribute(
		"aria-invalid",
		"true",
	);
	// Typing again clears it.
	await form.getByRole("textbox", { name: /Ticket/ }).fill("430");
	await expect(form.getByRole("alert")).toHaveCount(0);
});

test("a command without arguments runs at once in the thread; with no thread and no channel open its form says it needs one", async ({
	page,
}) => {
	await setup(page);
	const asked = await mockRunCommand(page);
	// Not a channel (there a command starts a thread, #769): the inbox, where no thread can start.
	await mockInbox(page, []);
	await page.goto("/inbox");
	await expect(page.getByRole("navigation", { name: "Conversations" })).toBeVisible();

	await openPalette(page);
	await page.keyboard.type("standup");
	await expect(palette(page).getByRole("option", { name: /Write my standup/ })).toBeVisible();
	await page.keyboard.press("Enter");
	const form = palette(page).getByRole("form", { name: "Write my standup" });
	await expect(form.getByRole("status")).toContainText("A command runs in a thread");
	await expect(form.getByRole("button", { name: "Run" })).toBeDisabled();
	expect(asked).toHaveLength(0);

	// The form's back button goes back to the root (#687), and Esc closes from there.
	await form.getByRole("button", { name: "Back" }).click();
	await expect(form).toHaveCount(0);
	await expect(palette(page).getByRole("option", { name: /Write my standup/ })).toBeVisible();
	await page.keyboard.press("Escape");
	await expect(palette(page)).toBeHidden();
	await openThread(page);
	await openPalette(page);
	await page.keyboard.type("standup");
	await expect(palette(page).getByRole("option", { name: /Write my standup/ })).toBeVisible();
	await page.keyboard.press("Enter");
	await expect(palette(page)).toBeHidden();
	expect(asked).toEqual([
		{ extension: "acme-flow", command: "standup", body: { thread: "msg_root", args: {} } },
	]);
});

test("the state of an invocation: waiting for the runner, and failed with the daemon's reason", async ({
	page,
}) => {
	const stream = await setup(page);
	await openThread(page);
	const lines = page.getByRole("list", { name: "Commands in this thread" });

	stream.publish(invoked(1, true));
	await expect(lines).toContainText("/gate is waiting for your agent's runner.");
	stream.publish(
		hubEvent(2, "command.finished", "thread:msg_root", {
			invocation_id: "cmi_1",
			agent_id: "agt_anna",
			state: "failed",
			reason: "the prompt file is missing",
			thread_id: "msg_root",
		}),
	);
	await expect(lines).toContainText("/gate failed.");
	await expect(lines).toContainText("the prompt file is missing");
	await page.screenshot({ path: screenshotPath("668-invocation-failed.png") });
});

test("/ at the start of the composer offers your commands; /gate 430 runs one instead of posting", async ({
	page,
}) => {
	await setup(page);
	const asked = await mockRunCommand(page);
	const posts = await mockPost(page, "/v1/threads/msg_root/replies", ({ body }) =>
		message("msg_new", "msg_root", annasAgent, body, "2026-12-01T10:08:00Z"),
	);
	await openThread(page);
	const composer = page.getByRole("combobox", { name: "Reply in thread" });

	await composer.pressSequentially("/");
	const options = page.getByRole("listbox", { name: "People and agents" }).getByRole("option");
	await expect(options).toHaveText([
		/^\/gate\s*Is this needed\?$/,
		/^\/standup\s*Write my standup$/,
	]);
	await composer.pressSequentially("ga");
	await expect(options).toHaveText([/^\/gate\s*Is this needed\?$/]);
	await composer.press("Enter");
	await expect(composer).toHaveValue("/gate ");
	await composer.pressSequentially("430 depth=long");
	await composer.press("Enter");

	await expect(composer).toHaveValue("");
	expect(asked).toEqual([
		{
			extension: "acme-flow",
			command: "gate",
			body: { thread: "msg_root", args: { ticket: "430", depth: "long" } },
		},
	]);
	expect(posts).toHaveLength(0);
});

test("an unknown /xyz posts as text, as before", async ({ page }) => {
	await setup(page);
	const asked = await mockRunCommand(page);
	const posts = await mockPost(page, "/v1/threads/msg_root/replies", ({ body }) =>
		message("msg_new", "msg_root", annasAgent, body, "2026-12-01T10:08:00Z"),
	);
	await openThread(page);
	const composer = page.getByRole("combobox", { name: "Reply in thread" });

	await composer.fill("/xyz 1");
	await composer.press("Enter");

	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]?.postDataJSON()).toMatchObject({ body: "/xyz 1" });
	expect(asked).toHaveLength(0);
});

test("a command in a composer that starts a thread says it needs one, and keeps the text", async ({
	page,
}) => {
	await setup(page);
	const asked = await mockRunCommand(page);
	// A direct conversation keeps its composer; a channel has none (#769: its New thread form starts the command's thread).
	await mockConversations(page, [directConversation("spc_bob", [anna, bob])]);
	await mockConversationThreads(page, "spc_bob", []);
	await page.goto("/direct/spc_bob");
	const composer = page.getByRole("combobox", { name: "Message Bob" });

	await composer.fill("/gate 430");
	await composer.press("Enter");

	await expect(page.getByText("A command runs in a thread")).toBeVisible();
	await expect(composer).toHaveValue("/gate 430");
	expect(asked).toHaveLength(0);
});

test("the catalog is live: a linked extension appears and an unlinked one goes, without a reload", async ({
	page,
}) => {
	const stream = await setup(page);
	await mockCommands(page, []);
	await openThread(page);
	await openPalette(page);
	await page.keyboard.type("standup");
	await expect(palette(page).getByRole("option", { name: /Write my standup/ })).toHaveCount(0);

	stream.publish(
		hubEvent(1, "extension.registered", "unit:usr_anna", {
			user_id: "usr_anna",
			extension_id: "acme-flow",
			name: "Acme flow",
			version: "1.0.0",
			commands: [
				{
					id: "standup",
					kind: "prompt",
					title: "Write my standup",
					description: "Three lines for the team channel.",
					effects: "write",
				},
			],
		}),
	);
	await expect(palette(page).getByRole("option", { name: /Write my standup/ })).toBeVisible();

	stream.publish(
		hubEvent(2, "extension.unlinked", "unit:usr_anna", {
			user_id: "usr_anna",
			extension_id: "acme-flow",
		}),
	);
	await expect(palette(page).getByRole("option", { name: /Write my standup/ })).toHaveCount(0);
});

// A reference argument (#732): the hub's `/review` takes one of the thread's pull requests.
const review: Command = {
	extension_id: "hub",
	extension_name: "Hub",
	source: "hub",
	id: "review",
	kind: "prompt",
	title: "Review a pull request",
	description: "What a pull request changes, its risks, missing tests, and a verdict.",
	effects: "read",
	args: [
		{
			id: "pr",
			title: "Pull request",
			description: "One of the thread's pull requests, or owner/repo#812, #812 or its URL.",
			type: "reference",
			kinds: ["pull_request"],
			required: true,
		},
	],
	prompt: "Review the pull request {{arg.pr}}.",
};

const linkedPR: Reference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 812,
	url: "https://github.com/acme/web-app/pull/812",
	label: "acme/web-app#812",
	title: "Fix the login redirect",
	state: "open",
	source: "webhook",
	linked_by: "message",
	ci: { state: "failed", done: 5, total: 5, failed: 2 },
};
const linkedIssue: Reference = {
	kind: "issue",
	repo: "acme/web-app",
	number: 77,
	url: "https://github.com/acme/web-app/issues/77",
	label: "acme/web-app#77",
	title: "Login fails on Safari",
	state: "open",
	source: "webhook",
	linked_by: "message",
};

async function openReview(page: Page) {
	await openPalette(page);
	await page.keyboard.type("review a pull");
	await expect(palette(page).getByRole("option", { name: /Review a pull request/ })).toBeVisible();
	await page.keyboard.press("Enter");
	return palette(page).getByRole("form", { name: "Review a pull request" });
}

test("⌘K → Review a pull request offers the thread's pull requests with state and CI, not its issues; one click runs it", async ({
	page,
}) => {
	await setup(page);
	await mockCommands(page, [gate, standup, review]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { references: [linkedPR, linkedIssue] }),
	);
	const asked = await mockRunCommand(page);
	await openThread(page);

	const form = await openReview(page);
	const picks = form.getByRole("list", { name: "Pull request from this thread" });
	const pr = picks.getByRole("button", { name: /acme\/web-app#812/ });
	await expect(pr).toContainText("Open");
	await expect(pr).toContainText("CI failed · 2 of 5");
	// The title is in the tag (#835), once, not on a line under it.
	await expect(pr.locator("[data-reference-title]")).toHaveText("Fix the login redirect");
	await expect(pr.getByText("Fix the login redirect", { exact: true })).toHaveCount(1);
	await expect(picks.getByRole("button")).toHaveCount(1); // the issue is left out: it takes a pull request
	await page.screenshot({ path: screenshotPath("732-reference-picker.png") });

	await pr.click();
	await expect(palette(page)).toBeHidden();
	expect(asked).toEqual([
		{
			extension: "hub",
			command: "review",
			body: { thread: "msg_root", args: { pr: "acme/web-app#812" } },
		},
	]);
});

test("a hub command's form shows its prompt under Show prompt, folded; a linked command's stays on its machine (#738)", async ({
	page,
}) => {
	await setup(page);
	await mockCommands(page, [gate, standup, review]);
	await openThread(page);

	const form = await openReview(page);
	const disclosure = form.getByTestId("command-prompt");
	await expect(disclosure.getByText("Show prompt")).toBeVisible();
	await expect(disclosure.getByText("Review the pull request")).toBeHidden();
	await disclosure.getByText("Show prompt").click();
	await expect(disclosure.getByText("Review the pull request")).toBeVisible();
	await expect(disclosure).toContainText("What your agent will follow");
	await page.screenshot({ path: screenshotPath("738-command-prompt.png") });

	await form.getByRole("button", { name: "Back" }).click();
	const search = palette(page).getByRole("combobox", { name: "Search actions and places" });
	await search.fill("is this needed");
	await expect(palette(page).getByRole("option", { name: /Is this needed\?/ })).toBeVisible();
	await search.press("Enter");
	const gateForm = palette(page).getByRole("form", { name: "Is this needed?" });
	await expect(gateForm.getByRole("textbox", { name: /Ticket/ })).toBeVisible();
	await expect(gateForm.getByTestId("command-prompt")).toHaveCount(0);
});

test("a command an admin turned off is refused in its own words, on the form (#738)", async ({
	page,
}) => {
	await setup(page);
	await mockCommands(page, [gate, standup, review]);
	await mockRunCommand(page, () => ({
		problem: {
			type: "about:blank",
			title: "Conflict",
			status: 409,
			code: "command_turned_off",
			detail: "an admin turned this command off",
			hint: "Ask an admin of this hub to turn it on again.",
		},
	}));
	await openThread(page);

	const form = await openReview(page);
	await form.getByRole("textbox", { name: /Pull request/ }).fill("#812");
	await form.getByRole("button", { name: "Run" }).click();
	await expect(form.getByRole("alert")).toHaveText(
		"An admin turned this command off. Ask an admin of this hub to turn it on again.",
	);
});

test("a thread with no pull request says so, and a typed owner/repo#12 runs; something else is refused before it is sent", async ({
	page,
}) => {
	await setup(page);
	await mockCommands(page, [gate, standup, review]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { references: [linkedIssue] }),
	);
	const asked = await mockRunCommand(page);
	await openThread(page);

	const form = await openReview(page);
	await expect(form.getByRole("status")).toHaveText(
		"This thread references no pull request yet. Type one below: owner/repo#12, #12 or its URL.",
	);
	const typed = form.getByRole("textbox", { name: /Pull request/ });
	await typed.fill("the login fix");
	await form.getByRole("button", { name: "Run" }).click();
	await expect(form.getByRole("alert")).toHaveText(
		"Pick one of the thread's for Pull request, or write it as owner/repo#12, #12 or its URL.",
	);
	expect(asked).toHaveLength(0);

	await typed.fill("acme/web-app#9");
	await form.getByRole("button", { name: "Run" }).click();
	await expect(palette(page)).toBeHidden();
	expect(asked).toEqual([
		{
			extension: "hub",
			command: "review",
			body: { thread: "msg_root", args: { pr: "acme/web-app#9" } },
		},
	]);
});

test("a bare /review in the composer opens its form with the thread's pull requests; /review #812 runs at once", async ({
	page,
}) => {
	await setup(page);
	await mockCommands(page, [gate, standup, review]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { references: [linkedPR] }),
	);
	const asked = await mockRunCommand(page);
	const posts = await mockPost(page, "/v1/threads/msg_root/replies", ({ body }) =>
		message("msg_new", "msg_root", annasAgent, body, "2026-12-01T10:08:00Z"),
	);
	await openThread(page);
	const composer = page.getByRole("combobox", { name: "Reply in thread" });

	await composer.pressSequentially("/review #812");
	await composer.press("Enter");
	await expect(composer).toHaveValue("");
	expect(asked).toEqual([
		{ extension: "hub", command: "review", body: { thread: "msg_root", args: { pr: "#812" } } },
	]);

	await composer.pressSequentially("/review");
	await composer.press("Enter");
	await expect(composer).toHaveValue("/review ");
	await composer.press("Enter");
	const form = palette(page).getByRole("form", { name: "Review a pull request" });
	await expect(
		form
			.getByRole("list", { name: "Pull request from this thread" })
			.getByRole("button", { name: /acme\/web-app#812/ }),
	).toBeVisible();
	expect(asked).toHaveLength(1); // nothing ran: the form waits for a pick
	expect(posts).toHaveLength(0);
});
