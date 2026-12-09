// Settings → Hub → Repos (#617): the org's repo list in the web app. Everyone reads it, admins add (a remote, or a
// suggestion in one click) and remove (after a confirmation); `repo.added` and `repo.removed` from the event stream
// change the list, the pickers and the channel header's repo tag, in every open tab.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	bootstrapExample,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockOrgRepoAdmin,
	mockServerInfo,
	mockSession,
	mockThread,
	mockUsers,
	orgRepo,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

const webApp = "github.com/acme/web-app";
const api = "github.com/acme/api";
const docs = "github.com/acme/docs";
const dev = { ...channel("dev", "Building the hub with the hub"), repo: webApp };

const root = message(
	"msg_root",
	"msg_root",
	anna,
	"The billing UI needs a retry.",
	"2026-12-01T10:05:00Z",
);

const member = {
	...bootstrapExample,
	me: { ...bootstrapExample.me, user: { ...bootstrapExample.me.user, role: "member" as const } },
};

const added = (seq: number, remote: string, name: string) =>
	hubEvent(seq, "repo.added", `repo:repo_${name}`, {
		repo_id: `repo_${name}`,
		remote,
		name,
		default_branch: "main",
		added_by: anna.id,
	});
const removedEvent = (seq: number, remote: string, id: string) =>
	hubEvent(seq, "repo.removed", `repo:${id}`, { repo_id: id, remote, removed_by: anna.id });

/** One tab of the app: the hub with the org's repos (web-app, docs; api is only reported), a live stream, a #dev with a repo. */
async function openTab(page: Page, role: "admin" | "member" = "admin") {
	await mockServerInfo(page);
	await mockSession(page, role === "admin" ? bootstrapExample : member);
	await mockUsers(page, [
		bootstrapExample.me.user,
		{
			...bootstrapExample.me.user,
			id: bob.id,
			handle: bob.handle,
			display_name: bob.display_name,
			email: "bob@acme.test",
			role: "member",
		},
	]);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, []);
	const stream = await mockLiveEventStream(page);
	const hub = await mockOrgRepoAdmin(page, {
		repos: [orgRepo(webApp, "Web app"), orgRepo(docs, "Docs")],
		suggestions: [{ remote: api, reported_by: [annasAgent] }],
	});
	return { stream, hub };
}

const list = (page: Page) => page.getByRole("region", { name: "The org's repos" });
const rowsOf = (page: Page) => list(page).getByTestId("repo-row");
const suggestions = (page: Page) => page.getByTestId("repo-suggestions");
const header = (page: Page) => page.getByRole("region", { name: "#dev" });
const tag = (page: Page) => header(page).getByTestId("channel-repo-tag");
const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });

/** Opens Settings → Hub → Repos from #dev, inside the app (no reload), with the keys a person uses. */
async function openRepos(page: Page) {
	await page.goto("/channels/dev");
	await expect(tag(page)).toHaveText("acme/web-app");
	await page.keyboard.press("g");
	await page.keyboard.press("h");
	await expect(page).toHaveURL(/\/settings\/repos$/);
	await expect(page.getByRole("heading", { level: 1, name: "Repos" })).toBeVisible();
}

test.describe("an admin", () => {
	test("sees the org's repos with their remote, branch, who added them and when", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await openRepos(page);

		await expect(rowsOf(page)).toHaveCount(2);
		const web = rowsOf(page).filter({ hasText: "Web app" });
		await expect(web).toContainText("acme/web-app");
		await expect(web).toContainText("main");
		await expect(web).toContainText("Added by Anna · Dec 1, 2026");
		// The whole remote is the hint of the short form.
		await expect(web.getByText("acme/web-app")).toHaveAttribute("title", webApp);
		await expect(
			web.getByRole("button", { name: "Remove acme/web-app from the list" }),
		).toBeVisible();
		await expect(page.getByRole("form", { name: "Add a repo" })).toBeVisible();
	});

	test("adds a repo: it shows in the list and in the channel's repo picker, with no reload", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openRepos(page);

		await page.getByLabel("Remote").fill("git@github.com:acme/billing.git");
		await page.getByLabel("Name").fill("Billing");
		await page.getByLabel("Default branch").fill("trunk");
		await page.getByRole("button", { name: "Add repo" }).click();
		await expect
			.poll(() => hub.added)
			.toEqual([
				{ remote: "git@github.com:acme/billing.git", name: "Billing", default_branch: "trunk" },
			]);
		// The list changes with the event, never with the response.
		await expect(rowsOf(page)).toHaveCount(2);
		stream.publish(added(1, "github.com/acme/billing", "Billing"));
		await expect(rowsOf(page)).toHaveCount(3);
		await expect(rowsOf(page).filter({ hasText: "Billing" })).toContainText("acme/billing");
		await expect(page.getByLabel("Remote")).toHaveValue("");

		await page.getByRole("button", { name: /Back to app/ }).click();
		await expect(tag(page)).toBeVisible();
		await tag(page).click();
		await expect(palette(page).getByRole("option", { name: /acme\/billing/ })).toBeVisible();
	});

	test("adds a suggestion in one click; the agents that report it are named", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openRepos(page);

		const suggestion = suggestions(page).getByTestId("repo-suggestion");
		await expect(suggestion).toHaveCount(1);
		await expect(suggestion).toContainText("acme/api");
		await expect(suggestion).toContainText("Reported by Anna's agent");
		await suggestion.getByRole("button", { name: "Add acme/api to the list" }).click();

		await expect.poll(() => hub.added).toEqual([{ remote: api }]);
		stream.publish(added(1, api, "api"));
		await expect(rowsOf(page).filter({ hasText: "acme/api" })).toHaveCount(1);
		await expect(suggestions(page).getByTestId("repo-suggestion")).toHaveCount(0);
		await expect(suggestions(page)).toContainText("every repo agents report is on the list");
	});

	test("sees the hub's error and its hint when the remote is refused", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openRepos(page);

		hub.problem = {
			type: "about:blank",
			title: "Not a git remote",
			status: 422,
			code: "invalid_repo",
			hint: "Use host/owner/name, like github.com/acme/web-app.",
		};
		await page.getByLabel("Remote").fill("/home/anna/code/web-app");
		await page.getByRole("button", { name: "Add repo" }).click();
		await expect(
			page.getByText("Use host/owner/name, like github.com/acme/web-app."),
		).toBeVisible();
		// What was typed stays, to correct it.
		await expect(page.getByLabel("Remote")).toHaveValue("/home/anna/code/web-app");

		hub.problem = {
			type: "about:blank",
			title: "Already on the list",
			status: 409,
			code: "repo_already_added",
			hint: "Find it in the list above.",
		};
		await page.getByRole("button", { name: "Add repo" }).click();
		await expect(page.getByText("Find it in the list above.")).toBeVisible();
	});

	test("removes a repo after a confirmation that says references are kept; #dev shows it as removed", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openRepos(page);

		await page.getByRole("button", { name: "Remove acme/web-app from the list" }).click();
		const dialog = page.getByRole("dialog", { name: "Remove acme/web-app from the list?" });
		await expect(dialog).toContainText("keep it and show it as removed");
		await dialog.getByRole("button", { name: "Cancel" }).click();
		await expect(dialog).toBeHidden();
		expect(hub.removed).toEqual([]);

		await page.getByRole("button", { name: "Remove acme/web-app from the list" }).click();
		await page
			.getByRole("dialog", { name: "Remove acme/web-app from the list?" })
			.getByRole("button", { name: "Remove" })
			.click();
		await expect.poll(() => hub.removed).toEqual(["repo_web-app"]);
		await expect(rowsOf(page)).toHaveCount(2);
		stream.publish(removedEvent(1, webApp, "repo_web-app"));
		await expect(rowsOf(page)).toHaveCount(1);
		await expect(rowsOf(page).filter({ hasText: "acme/web-app" })).toHaveCount(0);

		// #dev keeps the repo and reads it as removed; the picker no longer offers it.
		await page.getByRole("button", { name: /Back to app/ }).click();
		await expect(tag(page)).toContainText("removed");
		await expect(tag(page)).toHaveAttribute("data-removed", "true");
		await tag(page).click();
		await expect(palette(page).getByRole("option", { name: /acme\/docs/ })).toBeVisible();
		await expect(palette(page).getByRole("option", { name: /acme\/web-app\s*github/ })).toHaveCount(
			1,
		);
	});

	test("a repo that was removed and is reported again comes back as a suggestion", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openRepos(page);
		await expect(suggestions(page).getByTestId("repo-suggestion")).toHaveCount(1);

		hub.repos = hub.repos.filter((repo) => repo.remote !== docs);
		hub.suggestions.push({ remote: docs, reported_by: [annasAgent] });
		stream.publish(removedEvent(1, docs, "repo_docs"));
		await expect(rowsOf(page)).toHaveCount(1);
		await expect(suggestions(page).getByTestId("repo-suggestion")).toHaveCount(2);
	});
});

test.describe("a member", () => {
	test("reads the list and the suggestions but can't add or remove", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page, "member");
		await openRepos(page);

		await expect(rowsOf(page)).toHaveCount(2);
		await expect(suggestions(page).getByTestId("repo-suggestion")).toHaveCount(1);
		await expect(page.getByRole("button", { name: /^Remove / })).toHaveCount(0);
		await expect(page.getByRole("button", { name: /^Add / })).toHaveCount(0);
		await expect(page.getByRole("form", { name: "Add a repo" })).toHaveCount(0);

		// Only Repos is theirs of the Hub group.
		const nav = page.getByRole("navigation", { name: "Settings" });
		await expect(nav.getByRole("link", { name: "Repos" })).toBeVisible();
		await expect(nav.getByRole("link", { name: "About" })).toHaveCount(0);
		await expect(nav.getByRole("link", { name: "Audit log" })).toHaveCount(0);
	});
});

test("the event stream updates a second tab", async ({ page, context }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	const first = await openTab(page);
	await openRepos(page);

	const other = await context.newPage();
	await other.setViewportSize({ width: 1440, height: 900 });
	const second = await openTab(other, "member");
	await openRepos(other);
	await expect(rowsOf(other)).toHaveCount(2);

	// The admin's tab adds a repo; both tabs get the event.
	first.stream.publish(added(1, "github.com/acme/billing", "Billing"));
	second.stream.publish(added(1, "github.com/acme/billing", "Billing"));
	await expect(rowsOf(page)).toHaveCount(3);
	await expect(rowsOf(other)).toHaveCount(3);
	await expect(rowsOf(other).filter({ hasText: "Billing" })).toContainText("Added by Anna");

	first.stream.publish(removedEvent(2, "github.com/acme/billing", "repo_Billing"));
	second.stream.publish(removedEvent(2, "github.com/acme/billing", "repo_Billing"));
	await expect(rowsOf(other)).toHaveCount(2);
	await other.close();
});

test.describe("states", () => {
	test("the list is empty: what lands here and the next step", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		hub.repos = [];
		hub.suggestions = [];
		await openRepos(page);
		await expect(list(page)).toContainText("No repo on the list yet. Add one below");
	});

	test("a failing read says so and retries", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		let fail = true;
		await page.route(
			(url) => url.pathname === "/v1/repos",
			(route) =>
				fail
					? route.fulfill({
							status: 500,
							contentType: "application/problem+json",
							json: { type: "about:blank", title: "Broken", status: 500, code: "internal" },
						})
					: route.fulfill({ json: { data: hub.repos, next_cursor: null } }),
		);
		await openRepos(page);
		await expect(list(page)).toContainText("Couldn't read the org's repos.");
		fail = false;
		await list(page).getByRole("button", { name: "Try again" }).click();
		await expect(rowsOf(page)).toHaveCount(2);
	});
});

test.describe("screenshots", () => {
	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the page reads in ${theme}`, async ({ page }) => {
			await page.setViewportSize({ width: 1440, height: 900 });
			await openTab(page);
			await openRepos(page);
			await expect(rowsOf(page)).toHaveCount(2);
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await page.screenshot({ path: screenshotPath(`617-repos-settings-${theme}.png`) });
		});
	}

	test("the page reads at 390 px, and the confirmation too", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await openTab(page);
		await page.goto("/settings/repos");
		await expect(rowsOf(page)).toHaveCount(2);
		await page.screenshot({ path: screenshotPath("617-repos-settings-390.png"), fullPage: true });
		await page.getByRole("button", { name: "Remove acme/docs from the list" }).click();
		await expect(page.getByRole("dialog")).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath("617-repos-settings-confirm-390.png") });
	});

	test("the channel's and the thread's header read a removed repo as removed", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		const removedDev = { ...dev, repo_removed: true };
		await mockChannels(page, [removedDev]);
		await mockChannelThreads(page, removedDev, [thread(root, 0, root.created_at)]);
		await mockThread(
			page,
			{ ...thread(root, 0, root.created_at), repo: webApp, repo_removed: true },
			[root],
		);
		await page.goto("/channels/dev");
		await expect(tag(page)).toContainText("removed");
		await page.screenshot({ path: screenshotPath("617-channel-tag-removed-light.png") });
		await page.goto("/channels/dev/threads/msg_root");
		await expect(page.getByTestId("thread-repo")).toContainText("acme/web-app");
		await expect(page.getByTestId("thread-repo-removed")).toHaveText("removed");
		await page.screenshot({ path: screenshotPath("617-thread-repo-removed-light.png") });
	});
});
