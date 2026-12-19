// Chat (#27): the always-visible composer, optimistic send confirmed by the event stream, problems on the message,
// @ autocomplete with mention chips, sanitized Markdown, and starting a conversation.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	conversationCreated,
	directConversation,
	hubEvent,
	message,
	messagePosted,
	mockConversations,
	mockConversationThreads,
	mockCreateConversation,
	mockLiveEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	mockUsers,
	thread,
	user,
} from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
});

const chat = (page: Page) => page.getByRole("list", { name: "Messages" }).first();
const panel = (page: Page) => page.getByRole("region", { name: "Thread" });

test("DM your agent: a multi-line message starts the conversation, and the agent's reply arrives live", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const self = directConversation("spc_self", [anna, annasAgent]);
	const created = await mockCreateConversation(page, self);
	const sent = {
		...message("msg_q", "msg_q", anna, "", "2026-12-01T10:05:00Z"),
		channel_id: "spc_self",
	};
	const posts = await mockPost(page, "/v1/conversations/spc_self/messages", ({ body }) => ({
		...sent,
		body,
	}));
	await mockConversationThreads(page, "spc_self", []);

	await page.goto("/me");
	await expect(
		page.getByText("Say hello to your agent. It answers here, from your machine."),
	).toBeVisible();
	await mockConversations(page, [self]); // what the hub lists once the first message started it
	const composer = page.getByRole("combobox", { name: "Message Anna's agent" });
	await composer.fill("Can you check **#27**?");
	await composer.press("Shift+Enter");
	await composer.pressSequentially("Second line.");
	await composer.press("Enter");

	await expect(composer).toHaveValue("");
	await expect(chat(page).getByRole("article")).toContainText(["Sending…"]);
	expect((await created[0]?.postDataJSON()) as unknown).toEqual({ participants: ["anna/agent"] });
	await expect.poll(() => posts.length).toBe(1);
	const body = "Can you check **#27**?\nSecond line.";
	expect(posts[0]?.postDataJSON()).toEqual({ body });

	// The event stream confirms it: the pending message becomes the real one.
	stream.publish(conversationCreated(1, self), messagePosted(2, { ...sent, body }));
	const question = chat(page).getByRole("article");
	await expect(question).toHaveCount(1);
	await expect(question).not.toContainText("Sending…");
	await expect(question.getByRole("strong")).toHaveText("#27");

	const answer = {
		...message(
			"msg_a",
			"msg_q",
			annasAgent,
			"On it: `make e2e` is green.",
			"2026-12-01T10:06:00Z",
			{
				harness: "pi",
				label: "#27 web chat",
			},
		),
		channel_id: "spc_self",
	};
	stream.publish(messagePosted(3, answer));
	await expect(chat(page).getByRole("link", { name: "1 reply" })).toBeVisible();

	await mockThread(page, { ...thread({ ...sent, body }, 1, answer.created_at), kind: "direct" }, [
		{ ...sent, body },
		answer,
	]);
	await chat(page).getByRole("link", { name: "1 reply" }).click();
	await expect(page).toHaveURL(/\/me\/threads\/msg_q$/);
	await expect(panel(page).getByRole("article").last()).toContainText("On it: make e2e is green.");
	await expect(panel(page).getByRole("article").last()).toContainText("pi · #27 web chat");
	// The agent writes as itself, on Anna's behalf, never as Anna (ADR-0027): to Anna it is her agent (#160).
	await expect(panel(page).getByRole("article", { name: "Your agent" })).toContainText("Agent");
});

test("@ autocomplete, mention chips, and Markdown that can't run scripts", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	// A channel has no composer (#769): a direct conversation does.
	const withBob = directConversation("spc_bob", [anna, bob]);
	await mockConversations(page, [withBob]);
	await mockConversationThreads(page, "spc_bob", []);
	const posts = await mockPost(page, "/v1/conversations/spc_bob/messages", ({ body }) => ({
		...message("msg_m", "msg_m", anna, body, "2026-12-01T10:05:00Z"),
		channel_id: "spc_bob",
	}));

	await page.goto("/direct/spc_bob");
	const composer = page.getByRole("combobox", { name: "Message Bob" });
	await composer.pressSequentially("ping @bo");
	const options = page.getByRole("listbox", { name: "People and agents" }).getByRole("option");
	await expect(options).toHaveText([/^@bob\s*Bob$/, /^@bob\/agent\s*Bob's agent$/]);
	await composer.press("ArrowDown");
	await composer.press("Enter");
	await expect(composer).toHaveValue("ping @bob/agent ");
	await composer.pressSequentially("please");
	await composer.press("Enter");
	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]?.postDataJSON()).toEqual({ body: "ping @bob/agent please" });

	const inBob = (posted: ReturnType<typeof message>) => ({ ...posted, channel_id: "spc_bob" });
	stream.publish(
		messagePosted(
			1,
			inBob(message("msg_m", "msg_m", anna, "ping @bob/agent please", "2026-12-01T10:05:00Z")),
		),
		messagePosted(
			2,
			inBob(
				message(
					"msg_x",
					"msg_x",
					bob,
					[
						"<script>window.pwned = true</script>",
						'<img src=x onerror="window.pwned = true">',
						"[click](javascript:window.pwned=true) and [docs](https://example.test)",
					].join("\n\n"),
					"2026-12-01T10:06:00Z",
				),
			),
		),
	);
	const mention = chat(page).locator("[data-mention]");
	await expect(mention).toContainText("@bob/agent");
	const hostile = chat(page).getByRole("article").last();
	await expect(hostile.getByRole("link", { name: "docs" })).toHaveAttribute(
		"href",
		"https://example.test",
	);
	await expect(hostile.locator("script, img")).toHaveCount(0);
	const click = hostile.getByText("click");
	await expect(click).toBeVisible();
	expect(
		await click.evaluate((element) => element.closest("a")?.getAttribute("href") ?? ""),
	).not.toContain("javascript:");
	await click.click();
	expect(await page.evaluate("globalThis.pwned")).toBeUndefined();
});

test("New opens the people view of the command centre; picking one opens the conversation", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const withBob = directConversation("spc_bob", [
		anna,
		bob,
		{ ...bob, type: "agent", id: "agt_bob", handle: "bob/agent", display_name: "Bob's agent" },
	]);
	const created = await mockCreateConversation(page, withBob);
	await mockConversationThreads(page, "spc_bob", []);
	await mockUsers(page, [user(anna), user(bob)]);

	await page.goto("/");
	await page.getByRole("button", { name: "New conversation" }).click();
	const palette = page.getByRole("dialog", { name: "Command centre" });
	await palette.getByRole("combobox", { name: "Search actions and places" }).fill("bob");
	const options = palette.getByRole("listbox").getByRole("option");
	await expect(options).toHaveText([/Bob@bob/, /Bob's agent@bob\/agent/]);
	await mockConversations(page, [withBob]);
	await options.filter({ hasText: "Bob's agent" }).click();

	await expect(page).toHaveURL(/\/direct\/spc_bob$/);
	await expect(palette).toHaveCount(0);
	expect(created[0]?.postDataJSON()).toEqual({ participants: ["bob/agent"] });
	stream.publish(conversationCreated(1, withBob));
	await expect(page.getByRole("heading", { level: 1, name: "Bob, Bob's agent" })).toBeVisible();
	await expect(
		page
			.getByRole("navigation", { name: "Conversations" })
			.getByRole("link", { name: "Bob, Bob's agent" }),
	).toBeVisible();
});

test("someone who joins while the app is open can be mentioned without a reload", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockConversations(page, [directConversation("spc_bob", [anna, bob])]);
	await mockConversationThreads(page, "spc_bob", []);

	await page.goto("/direct/spc_bob");
	const composer = page.getByRole("combobox", { name: "Message Bob" });
	stream.publish(
		hubEvent(1, "user.joined", "user:usr_carol", {
			user_id: "usr_carol",
			handle: "carol",
			email: "carol@acme.test",
			display_name: "Carol",
			role: "member",
			provider: "dev",
			subject: "carol@acme.test",
		}),
	);
	await composer.pressSequentially("ping @car");
	await expect(
		page.getByRole("listbox", { name: "People and agents" }).getByRole("option"),
	).toHaveText([/^@carol\s*Carol$/, /^@carol\/agent\s*Carol's agent$/]);
});

// A conversation opened through someone's agent is the conversation with the person (#833), so its composer says who the
// messages are for: every message names the agent in `addressed` until the chip is removed.
test("a conversation opened through Bob's agent writes 'For Bob's agent': each message is addressed to it, until the chip is removed", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const withBob = directConversation("spc_bob", [anna, bob]);
	const created = await mockCreateConversation(page, withBob);
	await mockConversationThreads(page, "spc_bob", []);
	const posts = await mockPost(page, "/v1/conversations/spc_bob/messages", ({ body }) => ({
		...message("msg_m", "msg_m", anna, body, "2026-12-01T10:05:00Z"),
		channel_id: "spc_bob",
	}));

	await page.goto("/");
	await page.getByRole("button", { name: "New conversation" }).click();
	const palette = page.getByRole("dialog", { name: "Command centre" });
	await palette.getByRole("combobox", { name: "Search actions and places" }).fill("bob");
	await mockConversations(page, [withBob]);
	await palette
		.getByRole("listbox")
		.getByRole("option", { name: /Bob's agent/ })
		.click();
	await expect(page).toHaveURL(/\/direct\/spc_bob$/);
	expect(created[0]?.postDataJSON()).toEqual({ participants: ["bob/agent"] });
	stream.publish(conversationCreated(1, withBob));

	const composer = page.getByRole("combobox", { name: "Message Bob" });
	const chips = page.getByRole("list", { name: "This message is for" });
	await expect(chips.getByText("For Bob's agent")).toBeVisible();

	await composer.fill("Can you review the migration?");
	await composer.press("Enter");
	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]?.postDataJSON()).toEqual({
		body: "Can you review the migration?",
		addressed: ["bob/agent"],
	});

	// The chip comes back after a reload, as the draft does.
	await mockConversations(page, [withBob]);
	await page.reload();
	await expect(chips.getByText("For Bob's agent")).toBeVisible();

	// Removing the chip makes the messages go to Bob only.
	await chips
		.getByRole("button", { name: "Remove: this message is no longer for Bob's agent" })
		.click();
	await expect(chips).toHaveCount(0);
	await composer.fill("Thanks, Bob!");
	await composer.press("Enter");
	await expect.poll(() => posts.length).toBe(2);
	expect(posts[1]?.postDataJSON()).toEqual({ body: "Thanks, Bob!" });

	await page.reload();
	await expect(composer).toBeVisible();
	await expect(chips).toHaveCount(0);
});

test("a conversation opened through a person has no chip: its messages are for them", async ({
	page,
}) => {
	const withBob = directConversation("spc_bob", [anna, bob]);
	await mockConversations(page, [withBob]);
	await mockConversationThreads(page, "spc_bob", []);
	const posts = await mockPost(page, "/v1/conversations/spc_bob/messages", ({ body }) => ({
		...message("msg_m", "msg_m", anna, body, "2026-12-01T10:05:00Z"),
		channel_id: "spc_bob",
	}));

	await page.goto("/direct/spc_bob");
	await expect(page.getByRole("list", { name: "This message is for" })).toHaveCount(0);
	const composer = page.getByRole("combobox", { name: "Message Bob" });
	await composer.fill("Hi Bob");
	await composer.press("Enter");
	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]?.postDataJSON()).toEqual({ body: "Hi Bob" });
});
