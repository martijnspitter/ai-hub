// Chat (#27): the always-visible composer, optimistic send confirmed by the event stream, problems on the message,
// @ autocomplete with mention chips, sanitized Markdown, and starting a conversation.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	conversationCreated,
	directConversation,
	hubEvent,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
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

test("a refused message shows its problem and hint; retry reuses its key, discard drops it", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	const dev = channel("dev");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, []);
	let refuse = true;
	const posts = await mockPost(page, "/v1/channels/spc_dev/messages", ({ body }) =>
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
			: message("msg_ok", "msg_ok", anna, body, "2026-12-01T10:05:00Z"),
	);

	await page.goto("/channels/dev");
	const composer = page.getByRole("combobox", { name: "Message #dev" });
	await composer.fill("token here");
	await composer.press("Enter");

	const failed = chat(page).getByRole("listitem").last();
	await expect(failed.getByRole("alert")).toContainText("secret_detected");
	await expect(failed.getByRole("alert")).toContainText("Remove the secret and send again.");
	await expect(failed).toContainText("token here");

	refuse = false;
	await failed.getByRole("button", { name: "Retry" }).click();
	await expect.poll(() => posts.length).toBe(2);
	expect(posts[1]?.headers()["idempotency-key"]).toBe(posts[0]?.headers()["idempotency-key"]);
	await expect(failed.getByRole("alert")).toHaveCount(0);

	refuse = true;
	await composer.fill("another secret");
	await composer.press("Enter");
	const second = chat(page).getByRole("listitem").last();
	await expect(second.getByRole("alert")).toBeVisible();
	await second.getByRole("button", { name: "Discard" }).click();
	await expect(chat(page)).not.toContainText("another secret");
});

test("@ autocomplete, mention chips, and Markdown that can't run scripts", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	const dev = channel("dev");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, []);
	const posts = await mockPost(page, "/v1/channels/spc_dev/messages", ({ body }) =>
		message("msg_m", "msg_m", anna, body, "2026-12-01T10:05:00Z"),
	);

	await page.goto("/channels/dev");
	const composer = page.getByRole("combobox", { name: "Message #dev" });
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

	stream.publish(
		messagePosted(
			1,
			message("msg_m", "msg_m", anna, "ping @bob/agent please", "2026-12-01T10:05:00Z"),
		),
		messagePosted(
			2,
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
	await palette.getByRole("combobox", { name: "Search actions, places and messages" }).fill("bob");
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
	const dev = channel("dev");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, []);

	await page.goto("/channels/dev");
	const composer = page.getByRole("combobox", { name: "Message #dev" });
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
