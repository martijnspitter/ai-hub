// A channel's repo and a new thread's repo in the web (#522, #518, #604): the repo tag in the channel header, "Repo…" in its menu and in ⌘K open
// the `repos.channel` view of the command centre (the repos the hub knows, the channel's marked, "No repo") and runs
// `set_channel_repo`; the New thread form's Repo (#769) starts a thread in another repo (`repo` on `post_message`, then it resets);
// the thread header shows the thread's repo.

import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockListAgents,
	mockListRepos,
	mockLiveEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const webApp = "github.com/acme/web-app";
const api = "github.com/acme/api";
const dev = { ...channel("dev", "Building the hub with the hub"), repo: webApp };
const root = message(
	"msg_root",
	"msg_root",
	anna,
	"The billing UI needs a retry.",
	"2026-12-01T10:05:00Z",
);

/** The repos come from the org's list (`list_repos`); what an agent's runner reports is only a suggestion. */
async function knowRepos(page: Page) {
	// The legacy repo is reported by an agent only: it isn't on the org's list, so it must not be offered.
	await mockListAgents(page, [
		{
			agent: {
				id: annasAgent.id,
				kind: "personal",
				handle: annasAgent.handle,
				display_name: annasAgent.display_name,
				owner_user_id: anna.id,
				created_at: "2026-12-01T10:00:00Z",
			},
			on_behalf_of: anna,
			description: "",
			expertise: "",
			tags: [],
			repos: [webApp, api, "github.com/acme/docs", "github.com/acme/legacy"],
		},
	]);
	await mockListRepos(page, [webApp, api, "github.com/acme/docs"]);
}

/** Answers `POST /v1/channels/{id}/repo` with `respond`; records the bodies. */
async function mockSetChannelRepo(
	page: Page,
	respond: (body: { repo: string }) => { problem: object } | object = (body) => ({
		...dev,
		...(body.repo ? { repo: body.repo } : {}),
	}),
) {
	const sent: { repo: string }[] = [];
	await page.route(
		(url) => url.pathname === "/v1/channels/spc_dev/repo",
		(route) => {
			const body = route.request().postDataJSON() as { repo: string };
			sent.push(body);
			const answer = respond(body);
			return "problem" in answer
				? route.fulfill({
						status: 422,
						contentType: "application/problem+json",
						json: answer.problem,
					})
				: route.fulfill({ json: answer });
		},
	);
	return sent;
}

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
const box = (page: Page) =>
	palette(page).getByRole("combobox", { name: "Search actions and places" });
const rows = (page: Page) => palette(page).getByRole("listbox").getByRole("option");
const header = (page: Page) => page.getByRole("region", { name: "#dev" });
const tag = (page: Page) => header(page).getByTestId("channel-repo-tag");

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, { ...thread(root, 0, root.created_at), repo: api }, [root]);
	await knowRepos(page);
});

test.describe("a channel's repo", () => {
	test.beforeEach(async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
	});

	test("the header's menu opens the org's repos, the channel's marked, and No repo", async ({
		page,
	}) => {
		await mockLiveEventStream(page);
		await page.goto("/channels/dev");
		await expect(tag(page)).toHaveText("acme/web-app");
		await header(page).getByRole("button", { name: "Channel #dev" }).click();
		await page.getByRole("menuitem", { name: "Repo…" }).click();

		await expect(palette(page).getByText("Channel repo", { exact: true })).toBeVisible();
		await expect(box(page)).toBeFocused();
		await expect(rows(page)).toHaveText([
			/acme\/api\s*github\.com\/acme\/api/,
			/acme\/docs\s*github\.com\/acme\/docs/,
			/acme\/web-app\s*github\.com\/acme\/web-app · current/,
			/No repo/,
		]);
		// What only an agent's runner reports is a suggestion, not on the org's list: not offered.
		await expect(palette(page).getByText("acme/legacy")).toHaveCount(0);
	});

	test("↵ sets the repo; the header changes with channel.repo_set", async ({ page }) => {
		const stream = await mockLiveEventStream(page);
		const sent = await mockSetChannelRepo(page);
		await page.goto("/channels/dev");
		await header(page).getByRole("button", { name: "Channel #dev" }).click();
		await page.getByRole("menuitem", { name: "Repo…" }).click();
		await page.keyboard.type("docs");
		await expect(rows(page)).toHaveText([/acme\/docs/]);
		await page.keyboard.press("Enter");

		await expect(palette(page)).toBeHidden();
		await expect.poll(() => sent).toEqual([{ repo: "github.com/acme/docs" }]);
		stream.publish(
			hubEvent(1, "channel.repo_set", "channel:spc_dev", {
				space_id: "spc_dev",
				repo: "github.com/acme/docs",
				set_by: "usr_anna",
			}),
		);
		await expect(tag(page)).toHaveText("acme/docs");
	});

	test("⌘K in a channel has the action; No repo clears it", async ({ page }) => {
		const stream = await mockLiveEventStream(page);
		const sent = await mockSetChannelRepo(page);
		await page.goto("/channels/dev");
		await expect(header(page)).toBeVisible();
		await page.keyboard.press("ControlOrMeta+k");
		await page.keyboard.type("repo");
		await palette(page)
			.getByRole("option", { name: /Set the channel's repo…/ })
			.first()
			.click();
		await expect(palette(page).getByText("Channel repo", { exact: true })).toBeVisible();
		await rows(page).filter({ hasText: "No repo" }).click();

		await expect.poll(() => sent).toEqual([{ repo: "" }]);
		stream.publish(
			hubEvent(1, "channel.repo_set", "channel:spc_dev", {
				space_id: "spc_dev",
				set_by: "usr_anna",
			}),
		);
		await expect(tag(page)).toHaveText("No repo · Set repo");
	});

	test("an unknown repo shows the hub's hint", async ({ page }) => {
		await mockLiveEventStream(page);
		await mockSetChannelRepo(page, () => ({
			problem: {
				type: "about:blank",
				title: "The hub doesn't know this repo",
				status: 422,
				code: "unknown_repo",
				hint: "Start a runner in a checkout of the repo so it reports it.",
			},
		}));
		await page.goto("/channels/dev");
		await header(page).getByRole("button", { name: "Channel #dev" }).click();
		await page.getByRole("menuitem", { name: "Repo…" }).click();
		await rows(page).filter({ hasText: "acme/api" }).click();

		await expect(
			page.getByText("Start a runner in a checkout of the repo so it reports it."),
		).toBeVisible();
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the view reads in ${theme}`, async ({ page }) => {
			await mockLiveEventStream(page);
			await page.goto("/channels/dev");
			await header(page).getByRole("button", { name: "Channel #dev" }).click();
			await page.getByRole("menuitem", { name: "Repo…" }).click();
			await expect(rows(page)).toHaveCount(4);
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await page.screenshot({ path: screenshotPath(`522-channel-repo-${theme}.png`) });
		});
	}
});

test.describe("a new thread's repo", () => {
	test.beforeEach(async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await mockLiveEventStream(page);
	});

	const form = (page: Page) => page.getByRole("form", { name: "New thread in #dev" });
	const repoField = (page: Page) => form(page).getByRole("button", { name: /^Repo/ });
	// The thread a started message opens.
	test.beforeEach(async ({ page }) => {
		const created = message("msg_new", "msg_new", anna, "x", "2026-12-01T11:00:00Z");
		await mockThread(page, thread(created, 0, created.created_at), [created]);
	});
	const open = async (page: Page) => {
		await page.goto("/channels/dev");
		await page.getByRole("button", { name: "New thread" }).click();
		await expect(form(page)).toBeVisible();
	};

	test("the form's Repo starts as the channel's; its picker starts the thread in another repo (`repo` on `post_message`), then it resets", async ({
		page,
	}) => {
		const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) =>
			message("msg_new", "msg_new", anna, body.body, "2026-12-01T11:00:00Z"),
		);
		await open(page);
		await expect(repoField(page)).toContainText("acme/web-app");
		await expect(repoField(page)).toContainText("Channel's repo");

		await repoField(page).click();
		await expect(palette(page).getByText("Repo of the new thread", { exact: true })).toBeVisible();
		// A thread's repo can't be "none": the channel's own stays the default.
		await expect(rows(page)).toHaveText([
			/acme\/api/,
			/acme\/docs/,
			/acme\/web-app\s*github\.com\/acme\/web-app · current/,
		]);
		await page.keyboard.type("api");
		await page.keyboard.press("Enter");
		await expect(palette(page)).toBeHidden();
		await expect(repoField(page)).toContainText("acme/api");
		await expect(form(page)).toContainText("#dev's repo is acme/web-app.");

		await form(page).getByRole("textbox", { name: "Title" }).fill("Look at the invoices endpoint");
		await form(page).getByRole("button", { name: "Start thread" }).click();
		await expect.poll(() => posted.length).toBe(1);
		expect(posted[0]?.postDataJSON()).toEqual({
			body: "Look at the invoices endpoint",
			repo: api,
		});

		// A thread started: the form is empty again, in the channel's repo.
		await page.goto("/channels/dev");
		await page.getByRole("button", { name: "New thread" }).click();
		await expect(repoField(page)).toContainText("Channel's repo");
	});

	test("Use it puts the channel's repo back; the channel's own repo is not sent", async ({
		page,
	}) => {
		const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) =>
			message("msg_new", "msg_new", anna, body.body, "2026-12-01T11:00:00Z"),
		);
		await open(page);
		await repoField(page).click();
		await rows(page).filter({ hasText: "acme/docs" }).click();
		await expect(repoField(page)).toContainText("acme/docs");
		await form(page).getByRole("button", { name: "Use it" }).click();
		await expect(repoField(page)).toContainText("Channel's repo");

		await form(page).getByRole("textbox", { name: "Title" }).fill("And the next one");
		await form(page).getByRole("button", { name: "Start thread" }).click();
		await expect.poll(() => posted.length).toBe(1);
		expect(posted[0]?.postDataJSON()).toEqual({ body: "And the next one" });
	});

	test("⌘K has the action while the form is open", async ({ page }) => {
		await open(page);
		await page.keyboard.press("ControlOrMeta+k");
		await page.keyboard.type("new thread");
		await expect(palette(page)).toBeVisible();
		await expect(
			palette(page).getByRole("option", { name: /Choose the repo of the new thread/ }),
		).toBeVisible();
	});

	test("Esc in the picker leaves the picker only: the form is still there with what was typed", async ({
		page,
	}) => {
		await open(page);
		await form(page).getByRole("textbox", { name: "Title" }).fill("Half a thought");
		await repoField(page).click();
		await expect(palette(page).getByText("Repo of the new thread", { exact: true })).toBeVisible();
		// Esc goes back to the command centre's root (#687), and from there closes it.
		await page.keyboard.press("Escape");
		await expect(palette(page).getByText("Repo of the new thread", { exact: true })).toHaveCount(0);
		await page.keyboard.press("Escape");
		await expect(palette(page)).toBeHidden();
		await expect(form(page)).toBeVisible();
		await expect(form(page).getByRole("textbox", { name: "Title" })).toHaveValue("Half a thought");
	});

	test("a reply has no repo options", async ({ page }) => {
		await page.goto("/channels/dev/threads/msg_root");
		await expect(page.getByRole("region", { name: "Thread" })).toBeVisible();
		await expect(page.getByRole("button", { name: "Message options" })).toHaveCount(0);
	});

	test("the thread header shows the thread's repo in short form, the whole remote on hover", async ({
		page,
	}) => {
		await page.goto("/channels/dev/threads/msg_root");
		const repo = page.getByTestId("thread-repo");
		await expect(repo).toHaveText("acme/api");
		await expect(repo).toHaveAttribute("title", `The repo this thread works in: ${api}`);
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the form with another repo chosen reads in ${theme}`, async ({ page }) => {
			await open(page);
			await repoField(page).click();
			await rows(page).filter({ hasText: "acme/api" }).click();
			await expect(repoField(page)).toContainText("acme/api");
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await page.screenshot({ path: screenshotPath(`604-channel-header-${theme}.png`) });
		});
	}
});

test("on a phone: the header tag and menu open the view, and ↵ sets", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await mockLiveEventStream(page);
	const sent = await mockSetChannelRepo(page);
	await page.goto("/channels/dev");
	await expect(tag(page)).toBeVisible();

	await header(page).getByRole("button", { name: "Channel #dev" }).click();
	await page.getByRole("menuitem", { name: "Repo…" }).click();
	await expect(palette(page).getByRole("region", { name: "The agent" })).toHaveCount(0);
	await expect(rows(page)).toHaveCount(4);
	await rows(page).filter({ hasText: "acme/api" }).click();
	await expect.poll(() => sent).toEqual([{ repo: api }]);
});
