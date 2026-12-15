// Pull requests, issues, comments and commits mentioned in a message are links (#267): full URLs and `owner/repo#12`
// in their short form, new tab, never inside code; a bare `#12` stays text until the thread has a repo.
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	mockThreadSessions,
	overviewOf,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev");
const chat = (page: Page) => page.getByRole("list", { name: "Messages" }).first();

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await page
		.context()
		.route("https://github.com/**", (route) =>
			route.fulfill({ contentType: "text/html", body: "<title>GitHub</title>" }),
		);
});

async function showMessage(page: Page, body: string) {
	const root = message("msg_1", "msg_1", annasAgent, body, "2026-12-01T10:00:00Z");
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await page.goto("/channels/dev");
}

test("each kind of reference is a short link, code and bare numbers stay text", async ({
	page,
}) => {
	await showMessage(
		page,
		[
			"Pull https://github.com/acme/web-app/pull/12, issue https://github.com/acme/web-app/issues/13.",
			"Comment https://github.com/acme/web-app/pull/12#issuecomment-123 and commit https://github.com/acme/web-app/commit/1a2b3c4d5e6f.",
			"Short acme/api#7, step #1, post in #dev, C#.",
			"Code `acme/api#8` and:",
			"```\nhttps://github.com/acme/web-app/pull/99\nacme/api#9\n```",
			"[named](https://github.com/acme/web-app/pull/5) stays as written.",
		].join("\n\n"),
	);

	const link = (name: string) => chat(page).getByRole("link", { name, exact: true });
	await expect(link("acme/web-app#12")).toHaveAttribute(
		"href",
		"https://github.com/acme/web-app/pull/12",
	);
	await expect(link("acme/web-app#12")).toHaveAttribute(
		"title",
		"https://github.com/acme/web-app/pull/12",
	);
	await expect(link("acme/web-app#12")).toHaveAttribute("target", "_blank");
	await expect(link("acme/web-app#12")).toHaveAttribute("rel", "noopener noreferrer");
	await expect(link("acme/web-app#13")).toHaveAttribute(
		"href",
		"https://github.com/acme/web-app/issues/13",
	);
	await expect(link("acme/web-app#12 (comment)")).toHaveAttribute(
		"href",
		"https://github.com/acme/web-app/pull/12#issuecomment-123",
	);
	await expect(link("acme/web-app@1a2b3c4")).toHaveAttribute(
		"href",
		"https://github.com/acme/web-app/commit/1a2b3c4d5e6f",
	);
	await expect(link("acme/api#7")).toHaveAttribute("href", "https://github.com/acme/api/issues/7");
	await expect(link("named")).toBeVisible();

	// Text stays text: no repo for #1, #dev is a channel, code is code.
	await expect(chat(page)).toContainText("step #1, post in #dev, C#.");
	await expect(link("acme/api#8")).toHaveCount(0);
	await expect(link("acme/web-app#99")).toHaveCount(0);
	await expect(link("acme/api#9")).toHaveCount(0);
	await expect(chat(page).locator("code, pre").getByRole("link")).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("reference-links.png") });
});

test("a click opens the item in a new tab", async ({ page }) => {
	await showMessage(page, "See acme/web-app#12");
	const popup = page.waitForEvent("popup");
	await chat(page).getByRole("link", { name: "acme/web-app#12" }).click();
	expect((await popup).url()).toBe("https://github.com/acme/web-app/issues/12");
});

test("the side panel lists the items the hub found in a thread, with their state (#390)", async ({
	page,
}) => {
	const root = message(
		"msg_root",
		"msg_root",
		annasAgent,
		"Fix in https://github.com/acme/web-app/pull/12, see acme/api#7 and `acme/api#8`.",
		"2026-12-01T10:00:00Z",
	);
	const reply = message(
		"msg_r1",
		"msg_root",
		annasAgent,
		"Again: acme/web-app#12.",
		"2026-12-01T10:01:00Z",
	);
	const channelThread = thread(root, 1, reply.created_at);
	await mockChannelThreads(page, dev, [channelThread]);
	await mockThread(page, channelThread, [root, reply]);
	// The hub reads the mentions (once each, never from code); the panel lists what it says.
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", {
			references: [
				{
					kind: "pull_request",
					repo: "acme/web-app",
					number: 12,
					url: "https://github.com/acme/web-app/pull/12",
					label: "acme/web-app#12",
					state: "unknown",
				},
				{
					kind: "either",
					repo: "acme/api",
					number: 7,
					url: "https://github.com/acme/api/issues/7",
					label: "acme/api#7",
					state: "open",
				},
			],
		}),
	);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");

	const panel = page.getByRole("complementary", { name: "Overview" });
	// Each by its short label (#754), named in full.
	const items = panel.getByRole("link", { name: /^acme\// });
	await expect(items).toHaveCount(2);
	for (const name of [
		"acme/web-app#12, pull request on GitHub",
		"acme/api#7, pull request or issue on GitHub",
	]) {
		await expect(panel.getByRole("link", { name, exact: true })).toBeVisible();
	}
	await expect(items.locator("[data-reference-number]")).toHaveText(["#12", "#7"]);
	await expect(panel.getByRole("link", { name: "acme/api#7" })).toHaveAttribute(
		"href",
		"https://github.com/acme/api/issues/7",
	);
	// Each one reference tag (#729): an unknown state leaves the tag's state part out.
	const pull = panel.getByTestId("reference-row").filter({ hasText: "acme/web-app#12" });
	const either = panel.getByTestId("reference-row").filter({ hasText: "acme/api#7" });
	await expect(pull).toContainText("Pull request");
	await expect(pull.locator("[data-reference-tag]")).not.toHaveAttribute(
		"data-reference-tag-state",
	);
	await expect(either).toContainText("Pull request or issue");
	await expect(either.locator("[data-reference-tag]")).toHaveAttribute(
		"data-reference-tag-state",
		"Open",
	);
});

test("a bare #12 links when the thread has a repo and stays text when it has none", async ({
	page,
}) => {
	const root = message(
		"msg_root",
		"msg_root",
		annasAgent,
		"Fixed in #12, see also post in #dev.",
		"2026-12-01T10:00:00Z",
	);
	const withRepo = { ...thread(root, 0, root.created_at), repo: "github.com/acme/web-app" };
	await mockChannelThreads(page, dev, [withRepo]);
	await mockThread(page, withRepo, [root]);
	await mockThreadSessions(page, []);
	await page.goto("/channels/dev/threads/msg_root");
	const messages = page.getByRole("list", { name: "Messages" }).last();
	await expect(messages.getByRole("link", { name: "acme/web-app#12" })).toHaveAttribute(
		"href",
		"https://github.com/acme/web-app/issues/12",
	);
	await expect(messages.getByRole("link", { name: "#12", exact: true })).toHaveCount(0);

	// Without a repo: text, and #dev is still no item link.
	const bare = thread(root, 0, root.created_at);
	await mockThread(page, bare, [root]);
	await page.goto("/channels/dev/threads/msg_root");
	await expect(messages).toContainText("Fixed in #12, see also post in #dev.");
	await expect(messages.getByRole("link", { name: /#12/ })).toHaveCount(0);
});
