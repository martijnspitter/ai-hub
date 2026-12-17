// Settings → My agent → "Where your agent works" (#618): per runner of yours and per org repo, Automatic or a folder,
// the daemon's check of that folder arriving live, an environment row that is read-only, and whether the repo is checked
// out and what the daemon's clones weigh. Only the owner's own page: the hub sends the folders to the owner alone.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Locator, type Page, test } from "./fixtures";
import {
	annasAgent,
	hubEvent,
	mockLiveEventStream,
	mockOrgRepoAdmin,
	mockRunnerPlacements,
	mockRunners,
	mockServerInfo,
	mockSession,
	orgRepo,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Runner = components["schemas"]["Runner"];
type Placement = components["schemas"]["RunnerRepoPlacement"];

const webApp = "github.com/acme/web-app";
const api = "github.com/acme/api";
const docs = "github.com/acme/docs";

const laptop: Runner = {
	id: "run_laptop",
	agent_id: annasAgent.id,
	name: "hub daemon on anna-mbp",
	presence: "idle",
	presence_changed_at: "2026-12-09T10:00:00Z",
	harnesses: ["pi"],
	repos: [webApp],
	isolation: { name: "none", version: "" },
	keep_awake: false,
	keeping_awake: false,
	setup: { version: "", checks: [] },
	health: { ok: true, checks: [] },
	can_serve: [webApp, api],
	can_open_views: [],
	managed_clones_bytes: 482_344_960,
	registered_at: "2026-12-01T10:00:00Z",
	last_seen_at: "2026-12-09T10:00:00Z",
};

const automatic = (repo: string, id: string): Placement => ({
	repo_id: id,
	repo,
	mode: "automatic",
	folder: null,
	check: null,
	checked_at: null,
});
const folderOf = (
	repo: string,
	id: string,
	folder: string,
	check: Placement["check"] = null,
): Placement => ({
	repo_id: id,
	repo,
	mode: "folder",
	folder,
	check,
	checked_at: check ? "2026-12-09T10:05:00Z" : null,
});

const repos = [orgRepo(webApp, "Web app"), orgRepo(api, "API"), orgRepo(docs, "Docs")];
const idOf = (remote: string) => `repo_${remote.split("/").at(-1)}`;
const set = (
	seq: number,
	runnerId: string,
	remote: string,
	mode: "automatic" | "folder",
	folder = "",
) =>
	hubEvent(seq, "runner.repo_placement_set", `runner:${runnerId}`, {
		runner_id: runnerId,
		agent_id: annasAgent.id,
		repo_id: idOf(remote),
		mode,
		folder,
	});
const checked = (seq: number, remote: string, check: Placement["check"] & string) =>
	hubEvent(seq, "runner.repo_placement_checked", "runner:run_laptop", {
		runner_id: "run_laptop",
		agent_id: annasAgent.id,
		repo_id: idOf(remote),
		check,
	});

/** The page with one runner and the org's three repos; `placements` is what the hub holds for it. */
async function openPage(page: Page, placements: Placement[], runners: Runner[] = [laptop]) {
	await mockServerInfo(page);
	await mockSession(page);
	const stream = await mockLiveEventStream(page);
	await mockRunners(page, runners);
	await mockOrgRepoAdmin(page, { repos });
	const hub = await mockRunnerPlacements(page, { run_laptop: placements });
	await page.goto("/settings/agent");
	return { stream, hub };
}

const section = (page: Page) => page.getByTestId("placements");
const row = (page: Page, label: string) =>
	section(page).getByTestId("placement-row").filter({ hasText: label });
const folderField = (page: Page, label: string) =>
	row(page, label).getByRole("textbox", { name: `Folder in ${label} on hub daemon on anna-mbp` });
const chooseFolder = (target: Locator) =>
	target.getByRole("radio", { name: "This folder" }).check();
// A click, not `check()`: with a saved folder the radio only flips when the hub's event arrives.
const chooseAutomatic = (target: Locator) =>
	target.getByRole("radio", { name: /^Automatic/ }).click();

const defaults = () => [
	automatic(webApp, idOf(webApp)),
	automatic(api, idOf(api)),
	automatic(docs, idOf(docs)),
];

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
});

test("lists each org repo on each runner, Automatic by default, with what is checked out and the disk the clones use", async ({
	page,
}) => {
	await openPage(page, defaults());

	await expect(
		section(page).getByRole("heading", { name: "Where your agent works" }),
	).toBeVisible();
	await expect(
		section(page).getByRole("heading", { name: "hub daemon on anna-mbp" }),
	).toBeVisible();
	await expect(section(page).getByTestId("placement-disk")).toHaveText(
		"Clones the daemon made use 460 MB on this computer.",
	);
	await expect(section(page).getByTestId("placement-row")).toHaveCount(3);
	for (const label of ["acme/web-app", "acme/api", "acme/docs"]) {
		await expect(row(page, label).getByRole("radio", { name: /^Automatic/ })).toBeChecked();
		await expect(folderField(page, label)).toHaveCount(0);
	}
	await expect(row(page, "acme/web-app")).toContainText("Checked out");
	await expect(row(page, "acme/api")).toContainText("Cloned at the first wake");
	await expect(row(page, "acme/docs")).toContainText("Not available yet");
});

test("switches a repo to a folder, saves the path and sees the daemon's check arrive live", async ({
	page,
}) => {
	const { stream, hub } = await openPage(page, defaults());
	const web = row(page, "acme/web-app");

	await chooseFolder(web);
	const field = folderField(page, "acme/web-app");
	await expect(field).toHaveValue("");
	// Nothing to save until a path is typed.
	await expect(web.getByRole("button", { name: "Save" })).toBeDisabled();
	await field.fill("~/src/acme/web-app");
	await web.getByRole("button", { name: "Save" }).click();

	await expect
		.poll(() => hub.set)
		.toEqual([
			{
				runnerId: "run_laptop",
				repoId: idOf(webApp),
				body: { mode: "folder", folder: "~/src/acme/web-app" },
			},
		]);
	// The hub says it was saved: the check waits for the daemon.
	stream.publish(set(1, "run_laptop", webApp, "folder", "~/src/acme/web-app"));
	await expect(web.getByTestId("placement-check")).toHaveText(
		"Waiting for the daemon to check this folder…",
	);
	await expect(field).toHaveValue("~/src/acme/web-app");
	await expect(web.getByRole("button", { name: "Save" })).toBeDisabled();

	// The daemon looked.
	stream.publish(checked(2, webApp, "ok"));
	await expect(web.getByTestId("placement-check")).toHaveText(
		"The daemon found a checkout of this repo there.",
	);
	await expect(web.getByTestId("placement-check")).toHaveAttribute("data-check", "ok");
});

for (const [check, text] of [
	["not_found", "The daemon found no such folder on that computer."],
	["not_a_repo", "That folder is not a git repository."],
	["different_remote", "That folder is a checkout of a different repo."],
] as const) {
	test(`says so when the daemon finds ${check.replace(/_/g, " ")}`, async ({ page }) => {
		const { stream } = await openPage(page, [
			folderOf(webApp, idOf(webApp), "/Users/anna/src/elsewhere"),
			automatic(api, idOf(api)),
			automatic(docs, idOf(docs)),
		]);
		const web = row(page, "acme/web-app");
		await expect(web.getByTestId("placement-check")).toContainText("Waiting for the daemon");

		stream.publish(checked(1, webApp, check));
		await expect(web.getByTestId("placement-check")).toHaveText(text);
		await expect(web.getByTestId("placement-check")).toHaveAttribute("data-check", "problem");
	});
}

test("a changed folder drops the old check until it is saved", async ({ page }) => {
	await openPage(page, [
		folderOf(webApp, idOf(webApp), "/Users/anna/src/old", "not_found"),
		automatic(api, idOf(api)),
		automatic(docs, idOf(docs)),
	]);
	const web = row(page, "acme/web-app");
	await expect(web.getByTestId("placement-check")).toContainText("no such folder");
	await folderField(page, "acme/web-app").fill("/Users/anna/src/new");
	await expect(web.getByTestId("placement-check")).toHaveCount(0);
	await expect(web.getByRole("button", { name: "Save" })).toBeEnabled();
});

test("goes back to Automatic at once, and the row forgets the folder", async ({ page }) => {
	const { stream, hub } = await openPage(page, [
		folderOf(webApp, idOf(webApp), "/Users/anna/src/web", "ok"),
		automatic(api, idOf(api)),
		automatic(docs, idOf(docs)),
	]);
	const web = row(page, "acme/web-app");
	await expect(folderField(page, "acme/web-app")).toHaveValue("/Users/anna/src/web");

	await chooseAutomatic(web);
	await expect
		.poll(() => hub.set)
		.toEqual([{ runnerId: "run_laptop", repoId: idOf(webApp), body: { mode: "automatic" } }]);
	stream.publish(set(1, "run_laptop", webApp, "automatic"));
	await expect(folderField(page, "acme/web-app")).toHaveCount(0);
	await expect(web.getByRole("radio", { name: /^Automatic/ })).toBeChecked();
	await expect(web.getByTestId("placement-check")).toHaveCount(0);
});

test("choosing Automatic again before saving a folder only drops what was typed", async ({
	page,
}) => {
	const { hub } = await openPage(page, defaults());
	const api_ = row(page, "acme/api");
	await chooseFolder(api_);
	await folderField(page, "acme/api").fill("/tmp/api");
	await chooseAutomatic(api_);
	await expect(folderField(page, "acme/api")).toHaveCount(0);
	expect(hub.set).toEqual([]);
});

test("a repo the daemon's environment names is read-only and says so", async ({ page }) => {
	await openPage(page, [
		{
			...automatic(webApp, idOf(webApp)),
			check: "environment",
			checked_at: "2026-12-09T10:05:00Z",
		},
		automatic(api, idOf(api)),
		automatic(docs, idOf(docs)),
	]);
	const web = row(page, "acme/web-app");
	await expect(web.getByTestId("placement-environment")).toContainText(
		"Set by the daemon's environment",
	);
	await expect(web.getByRole("radio")).toHaveCount(0);
	await expect(web.getByRole("textbox")).toHaveCount(0);
	await expect(web.getByRole("button", { name: "Save" })).toHaveCount(0);
	// The other repos can still be chosen.
	await expect(row(page, "acme/api").getByRole("radio", { name: "This folder" })).toBeEnabled();
});

test("only your own runners are listed, and a folder event for someone else's runner shows nowhere", async ({
	page,
}) => {
	const { stream } = await openPage(page, defaults());
	await expect(section(page).getByTestId("placement-runner")).toHaveCount(1);

	stream.publish(set(1, "run_bobs", webApp, "folder", "/Users/bob/secret/web-app"));
	// A live change that did arrive shows, so the page has handled the stream before it is asked.
	stream.publish(set(2, "run_laptop", api, "folder", "/Users/anna/src/api"));
	await expect(folderField(page, "acme/api")).toHaveValue("/Users/anna/src/api");
	await expect(page.getByText("/Users/bob/secret/web-app")).toHaveCount(0);
	await expect(section(page).getByTestId("placement-runner")).toHaveCount(1);
});

test("says so when your agent has no runner yet", async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockOrgRepoAdmin(page, { repos });
	await page.goto("/settings/agent");
	await expect(section(page)).toContainText("Your agent has no computer yet.");
	await expect(section(page).getByTestId("placement-row")).toHaveCount(0);
});

test("says so, with a way to add repos, when the org has none", async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockRunners(page, [laptop]);
	await mockOrgRepoAdmin(page, { repos: [] });
	await mockRunnerPlacements(page, { run_laptop: [] });
	await page.goto("/settings/agent");
	await expect(section(page)).toContainText("The organisation has no repos yet");
	await section(page).getByRole("link", { name: "Add repos in Settings → Repos" }).click();
	await expect(page).toHaveURL(/\/settings\/repos$/);
});

test("has a loading and an error state, and retries", async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockRunners(page, [laptop]);
	await mockOrgRepoAdmin(page, { repos });
	let failing = true;
	await mockRunnerPlacements(page, { run_laptop: defaults() });
	await page.route(
		(url) => /^\/v1\/runners\/[^/]+\/repo-placements$/.test(url.pathname),
		(route) =>
			failing
				? route.fulfill({
						status: 500,
						contentType: "application/problem+json",
						json: {
							type: "about:blank",
							title: "Server error",
							status: 500,
							code: "internal",
							detail: "boom",
							hint: "Try again.",
						},
					})
				: route.fallback(),
	);
	await page.goto("/settings/agent");
	await expect(section(page)).toContainText("Couldn't load this computer's repos.");
	failing = false;
	await section(page).getByRole("button", { name: "Try again" }).click();
	await expect(section(page).getByTestId("placement-row")).toHaveCount(3);
});

test.describe("screenshots", () => {
	const states = () => [
		folderOf(webApp, idOf(webApp), "/Users/anna/src/acme/web-app", "ok"),
		folderOf(api, idOf(api), "/Users/anna/src/api", "different_remote"),
		{ ...automatic(docs, idOf(docs)), check: "environment" as const },
	];

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the page reads in ${theme}`, async ({ page }) => {
			await openPage(page, states());
			await page.evaluate(
				(value) => document.documentElement.setAttribute("data-theme", value),
				theme,
			);
			await expect(row(page, "acme/api").getByTestId("placement-check")).toBeVisible();
			await section(page).scrollIntoViewIfNeeded();
			await section(page).screenshot({
				path: screenshotPath(`618-where-agent-works-${theme}.png`),
			});
		});
	}

	test("the page reads at 390 px", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await openPage(page, states());
		await expect(row(page, "acme/api").getByTestId("placement-check")).toBeVisible();
		await section(page).scrollIntoViewIfNeeded();
		await section(page).screenshot({ path: screenshotPath("618-where-agent-works-390.png") });
	});
});
