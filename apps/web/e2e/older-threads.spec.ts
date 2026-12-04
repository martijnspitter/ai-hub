// Loading older threads (#63): a channel or conversation shows its latest threads; "Load older threads" pages back
// until there are no more.
import { expect, type Page, test } from "@playwright/test";
import {
	anna,
	annasAgent,
	bob,
	channel,
	directConversation,
	message,
	mockChannels,
	mockConversations,
	mockEventStream,
	mockServerInfo,
	mockSession,
	mockThreadPages,
	thread,
} from "./hub-mocks";

const dev = channel("dev");

function threadAt(id: string, minute: number, author = bob, channelId = dev.id) {
	const at = `2026-12-01T10:${String(minute).padStart(2, "0")}:00Z`;
	return thread({ ...message(id, id, author, `Thread ${id}`, at), channel_id: channelId }, 0, at);
}

const chat = (page: Page) => page.getByRole("list", { name: "Messages" }).first();
const loadOlder = (page: Page) => page.getByRole("button", { name: "Load older threads" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
});

test("a channel pages back through its older threads", async ({ page }) => {
	await mockChannels(page, [dev]);
	await page.route(
		(url) => url.pathname === "/v1/channels/dev",
		(route) => route.fulfill({ json: dev }),
	);
	const requests = await mockThreadPages(
		page,
		["/v1/channels/dev/threads", `/v1/channels/${dev.id}/threads`],
		[
			[threadAt("msg_c", 30), threadAt("msg_b", 20)],
			[threadAt("msg_a", 10)],
			[threadAt("msg_0", 0)],
		],
	);

	await page.goto("/channels/dev");
	await expect(chat(page).getByRole("article")).toHaveText([/Thread msg_b/, /Thread msg_c/]);

	await loadOlder(page).click();
	await expect(chat(page).getByRole("article")).toHaveText([
		/Thread msg_a/,
		/Thread msg_b/,
		/Thread msg_c/,
	]);
	await loadOlder(page).click();
	await expect(chat(page).getByRole("article")).toHaveCount(4);
	await expect(chat(page).getByRole("article").first()).toContainText("Thread msg_0");
	await expect(loadOlder(page)).toHaveCount(0);

	const afters = requests.map((request) => new URL(request.url()).searchParams.get("after"));
	expect(afters).toEqual([null, "page-1", "page-2"]);
});

test("a direct conversation pages back too; with one page there's nothing to load", async ({
	page,
}) => {
	const withBob = directConversation("spc_bob", [anna, bob]);
	await mockConversations(page, [withBob, directConversation("spc_self", [anna, annasAgent])]);
	await mockThreadPages(
		page,
		["/v1/conversations/spc_bob/threads"],
		[[threadAt("msg_new", 30, bob, "spc_bob")], [threadAt("msg_old", 10, bob, "spc_bob")]],
	);
	await mockThreadPages(page, ["/v1/conversations/spc_self/threads"], [[]]);

	await page.goto("/direct/spc_bob");
	await expect(chat(page).getByRole("article")).toHaveText([/Thread msg_new/]);
	await loadOlder(page).click();
	await expect(chat(page).getByRole("article")).toHaveText([/Thread msg_old/, /Thread msg_new/]);
	await expect(loadOlder(page)).toHaveCount(0);

	await page.goto("/me");
	await expect(
		page.getByText("Say hello to your agent. It answers here, from your machine."),
	).toBeVisible();
	await expect(loadOlder(page)).toHaveCount(0);
});
