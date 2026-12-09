// A channel's repo and a new thread's repo in the web (#522, #518, #604): the repo tag in the channel header, "Repo…" in its menu and in ⌘K open
// the `repos.channel` view of the command centre (the repos the hub knows, the channel's marked, "No repo") and runs
// `set_channel_repo`; "Start in another repo…" in the composer's menu starts a thread in another repo (`repo` on `post_message`, then it resets);
// the thread header shows the thread's repo.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockListAgents,
	mockLiveEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type AgentProfile = components["schemas"]["AgentProfile"];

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

const profile = (
	agent: { id: string; handle: string; display_name: string },
	owner: typeof anna | typeof bob,
	repos: string[],
): AgentProfile => ({
	agent: {
		id: agent.id,
		kind: "personal",
		handle: agent.handle,
		display_name: agent.display_name,
		owner_user_id: owner.id,
		created_at: "2026-12-01T10:00:00Z",
	},
	on_behalf_of: owner,
	description: "",
	expertise: "",
	tags: [],
	repos,
});

/** The repos the hub knows come from the agents' profiles; two agents report web-app, so it must show once. */
async function knowRepos(page: Page) {
	await mockListAgents(page, [
		profile(annasAgent, anna, [webApp, api]),
		profile({ id: "agt_bob", handle: "bob/agent", display_name: "Bob's agent" }, bob, [
			webApp,
			"github.com/acme/docs",
		]),
	]);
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
	palette(page).getByRole("combobox", { name: "Search actions, places and messages" });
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

	test("the header's menu opens the repos the hub knows, each once, the channel's marked, and No repo", async ({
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

	const line = (page: Page) => page.getByTestId("composer-repo-line");
	const composer = (page: Page) => page.getByRole("combobox", { name: "Message #dev" });
	const options = (page: Page) => page.getByRole("button", { name: "Message options" });
	const startElsewhere = (page: Page) =>
		page.getByRole("menuitem", { name: "Start in another repo…" });

	test("no repo chip beside Send; the composer's menu starts a thread in another repo, shown above the editor, then it resets", async ({
		page,
	}) => {
		const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) =>
			message("msg_new", "msg_new", anna, body.body, "2026-12-01T11:00:00Z"),
		);
		await page.goto("/channels/dev");
		await expect(composer(page)).toBeVisible();
		await expect(page.getByRole("button", { name: /^Repo: / })).toHaveCount(0);
		await expect(line(page)).toHaveCount(0);
		// The options sit at the editor's side, not beside Send.
		const send = await page.getByRole("button", { name: "Send" }).boundingBox();
		const menu = await options(page).boundingBox();
		expect((menu?.x ?? 0) + (menu?.width ?? 0)).toBeLessThanOrEqual(send?.x ?? 0);
		expect((await composer(page).boundingBox())?.x ?? 0).toBeGreaterThan(menu?.x ?? 0);

		await options(page).click();
		await startElsewhere(page).click();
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
		await expect(line(page)).toContainText("This thread will work in acme/api");
		// The line is above the editor.
		const lineBox = await line(page).boundingBox();
		expect((lineBox?.y ?? 0) + (lineBox?.height ?? 0)).toBeLessThanOrEqual(
			(await composer(page).boundingBox())?.y ?? 0,
		);

		await composer(page).fill("Look at the invoices endpoint");
		await composer(page).press("Enter");
		await expect.poll(() => posted.length).toBe(1);
		expect(posted[0]?.postDataJSON()).toEqual({
			body: "Look at the invoices endpoint",
			repo: api,
		});
		await expect(line(page)).toHaveCount(0);

		await composer(page).fill("And the next one");
		await composer(page).press("Enter");
		await expect.poll(() => posted.length).toBe(2);
		expect(posted[1]?.postDataJSON()).toEqual({ body: "And the next one" });
	});

	test("Change on the line opens the same view", async ({ page }) => {
		await page.goto("/channels/dev");
		await options(page).click();
		await startElsewhere(page).click();
		await rows(page).filter({ hasText: "acme/docs" }).click();
		await expect(line(page)).toContainText("acme/docs");
		await line(page).getByRole("button", { name: "Change" }).click();
		await expect(palette(page).getByText("Repo of the new thread", { exact: true })).toBeVisible();
	});

	test("⌘K has the action while the composer is on screen", async ({ page }) => {
		await page.goto("/channels/dev");
		await expect(composer(page)).toBeVisible();
		await page.keyboard.press("ControlOrMeta+k");
		await page.keyboard.type("another repo");
		await palette(page)
			.getByRole("option", { name: /Start in another repo…/ })
			.first()
			.click();
		await expect(palette(page).getByText("Repo of the new thread", { exact: true })).toBeVisible();
	});

	test("the keybinding opens the same view from the composer", async ({ page }) => {
		await page.goto("/channels/dev");
		await composer(page).click();
		await page.keyboard.press("ControlOrMeta+Shift+g");
		await expect(palette(page).getByText("Repo of the new thread", { exact: true })).toBeVisible();
	});

	test("a reply has no repo options", async ({ page }) => {
		await page.goto("/channels/dev/threads/msg_root");
		await expect(page.getByRole("region", { name: "Thread" })).toBeVisible();
		await expect(options(page)).toHaveCount(0);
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
		test(`the header tag and the line read in ${theme}`, async ({ page }) => {
			await page.goto("/channels/dev");
			await options(page).click();
			await startElsewhere(page).click();
			await rows(page).filter({ hasText: "acme/api" }).click();
			await expect(line(page)).toBeVisible();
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
