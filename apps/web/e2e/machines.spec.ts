// Settings → My agent → "Your machines" (#813): your agent's runners as the same rows /agent draws, kept current by the
// event stream (no polling), with loading, failed (retry) and empty states. The row draws the hub's verdict (ADR-0018):
// the daemon's version, each failing check with its detail and fix, one quiet line when all pass, and, offline, when it
// was last seen. The verdict is derived at read time, so a daemon's report makes the page read the runners again.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	hubEvent,
	mockLiveEventStream,
	mockOrgRepoAdmin,
	mockRunnerPlacements,
	mockRunners,
	mockServerInfo,
	mockSession,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { quietPeriod } from "./settle";

type Runner = components["schemas"]["Runner"];

const webApp = "github.com/acme/web-app";

const laptop: Runner = {
	id: "run_laptop",
	agent_id: annasAgent.id,
	name: "hub daemon on anna-mbp",
	presence: "idle",
	presence_changed_at: "2026-12-09T10:00:00Z",
	harnesses: ["pi"],
	repos: [webApp],
	isolation: { name: "nono", version: "0.83.0" },
	keep_awake: false,
	keeping_awake: false,
	setup: { version: "", checks: [] },
	health: { ok: true, checks: [] },
	can_serve: [],
	can_open_views: [],
	managed_clones_bytes: 0,
	registered_at: "2026-12-01T10:00:00Z",
	last_seen_at: "2026-12-09T10:00:00Z",
};

const desktop = { width: 1440, height: 1200 };

async function openSettings(page: Page, runners: Runner[]) {
	await page.setViewportSize(desktop);
	await mockServerInfo(page);
	await mockSession(page);
	const stream = await mockLiveEventStream(page);
	await mockRunners(page, runners);
	await mockOrgRepoAdmin(page, { repos: [] });
	await mockRunnerPlacements(page, {});
	return stream;
}

const card = (page: Page) => page.getByTestId("your-machines");

test("Settings → My agent lists your agent's runners as rows, and follows them live", async ({
	page,
}) => {
	const stream = await openSettings(page, [laptop]);
	await page.goto("/settings/agent");

	await expect(card(page).getByRole("heading", { name: "Your machines" })).toBeVisible();
	const rows = card(page).getByRole("list", { name: "Runners" });
	await expect(rows.getByRole("listitem")).toHaveCount(1);
	await expect(rows).toContainText("hub daemon on anna-mbp");
	await expect(rows).toContainText("idle");
	await expect(rows).toContainText("pi");
	await expect(rows).toContainText("nono 0.83.0");
	await expect(rows).toContainText(webApp);
	// The hub says no version and no checks: none is drawn, and none is guessed.
	await expect(rows.getByRole("list", { name: "Checks on your machine" })).toHaveCount(0);
	await expect(rows.locator("[data-machine-version]")).toHaveCount(0);

	// The daemon goes to work, then the machine is revoked: the card follows the stream.
	stream.publish(
		hubEvent(1, "runner.presence_changed", "runner:run_laptop", {
			runner_id: "run_laptop",
			agent_id: annasAgent.id,
			presence: "working",
		}),
	);
	await expect(rows).toContainText("working");
	stream.publish(
		hubEvent(2, "runner.revoked", "runner:run_laptop", {
			runner_id: "run_laptop",
			agent_id: annasAgent.id,
		}),
	);
	await expect(card(page).getByText("No runner yet.")).toBeVisible();
	await expect(card(page).getByRole("listitem")).toHaveCount(0);
});

const outdatedCheck = {
	key: "versions",
	ok: false,
	detail: "Your daemon is version 0.3.5 and this hub is 0.4.0.",
	fix: "hub update --version v0.4.0",
};
const passing = (...keys: string[]) =>
	keys.map((key) => ({ key, ok: true, detail: null, fix: null }));

const outdated: Runner = {
	...laptop,
	setup: { version: "0.3.5", checks: [] },
	health: { ok: false, checks: [outdatedCheck, ...passing("skill", "harness", "daemon")] },
};
const current: Runner = {
	...laptop,
	setup: { version: "0.4.0", checks: [] },
	health: { ok: true, checks: passing("versions", "skill", "harness", "daemon") },
};

test("an outdated daemon is a ✗ with the hub's words and the command that updates it", async ({
	page,
}) => {
	await openSettings(page, [outdated]);
	await page.goto("/settings/agent");

	const row = card(page).locator('[data-machine="run_laptop"]');
	await expect(row.locator("[data-machine-version]")).toHaveText("hub 0.3.5");
	const checks = row.getByRole("list", { name: "Checks on your machine" });
	await expect(checks.locator('[data-fact="versions"]')).toHaveAttribute("data-ok", "false");
	await expect(checks).toContainText("Your daemon is version 0.3.5 and this hub is 0.4.0.");
	await expect(checks).toContainText("hub update --version v0.4.0");
	// A failing machine lists every check; the quiet line is for a healthy one.
	await expect(checks.locator("[data-fact]")).toHaveCount(4);
	await expect(row).not.toContainText("All checks pass");
});

test("a failing check shows what the daemon found and its fix, the passing ones stay quiet", async ({
	page,
}) => {
	await openSettings(page, [
		{
			...current,
			health: {
				ok: false,
				checks: [
					...passing("versions"),
					{
						key: "skill",
						ok: false,
						detail: "The instructions for pi are out of date.",
						fix: "hub skill install",
					},
					...passing("harness", "daemon"),
				],
			},
		},
	]);
	await page.goto("/settings/agent");

	const checks = card(page).getByRole("list", { name: "Checks on your machine" });
	await expect(checks.locator('[data-ok="false"]')).toHaveCount(1);
	await expect(checks.locator('[data-fact="skill"]')).toContainText(
		"The instructions for pi are out of date.",
	);
	await expect(checks.locator('[data-fact="skill"]')).toContainText("hub skill install");
});

test("a machine whose checks all pass says so in one line", async ({ page }) => {
	await openSettings(page, [current]);
	await page.goto("/settings/agent");

	const row = card(page).locator('[data-machine="run_laptop"]');
	await expect(row.locator("[data-machine-version]")).toHaveText("hub 0.4.0");
	await expect(row.locator("[data-fact]")).toHaveCount(1);
	await expect(row.locator('[data-fact="checks"]')).toContainText("All checks pass");
	await expect(row.locator('[data-fact="checks"]')).toHaveAttribute("data-ok", "true");
});

test("an offline machine says when it was last seen, and an unknown one that it never was", async ({
	page,
}) => {
	await openSettings(page, [
		{
			...current,
			presence: "offline",
			presence_changed_at: "2026-12-09T10:00:00Z",
			last_seen_at: "2026-12-09T09:30:00Z",
		},
		{ ...current, id: "run_new", name: "anna-new", presence: "offline", last_seen_at: null },
		{ ...current, id: "run_on", name: "anna-on", presence: "idle" },
	]);
	await page.goto("/settings/agent");

	const old = card(page).locator('[data-machine="run_laptop"]');
	await expect(old).toContainText("last seen");
	await expect(old).not.toContainText("since");
	await expect(card(page).locator('[data-machine="run_new"]')).toContainText("never seen");
	await expect(card(page).locator('[data-machine="run_on"]')).toContainText("since");
});

test("after hub update and a daemon restart the ✗ turns ✓ live, with one read and no polling", async ({
	page,
}) => {
	const stream = await openSettings(page, []);
	let listed: Runner = outdated;
	let reads = 0;
	await page.route(
		(url) => url.pathname === "/v1/runners",
		(route) => {
			reads += 1;
			return route.fulfill({ json: { data: [listed], next_cursor: null } });
		},
	);
	await page.goto("/settings/agent");

	const row = card(page).locator('[data-machine="run_laptop"]');
	await expect(row.locator('[data-fact="versions"]')).toHaveAttribute("data-ok", "false");
	await expect(row.locator("[data-machine-version]")).toHaveText("hub 0.3.5");
	// The page's two cards (Your machines, Repos) list the runners once each.
	await expect.poll(() => reads).toBe(2);

	// The updated daemon reports its new version: the hub says so in the inventory event, and the verdict is read again.
	listed = current;
	stream.publish(
		hubEvent(1, "runner.inventory_reported", "runner:run_laptop", {
			runner_id: "run_laptop",
			agent_id: annasAgent.id,
			harnesses: ["pi"],
			repos: [webApp],
			isolation: "nono",
			isolation_version: "0.83.0",
			setup: { version: "0.4.0", checks: [] },
		}),
	);
	await expect(row.locator('[data-fact="checks"]')).toContainText("All checks pass");
	await expect(row.locator("[data-machine-version]")).toHaveText("hub 0.4.0");
	await expect(row.locator('[data-ok="false"]')).toHaveCount(0);
	await quietPeriod(page);
	expect(reads).toBe(3);
});

test("the same rows are on /agent", async ({ page }) => {
	await openSettings(page, [outdated]);
	await page.goto("/agent");

	const row = page.locator('[data-machine="run_laptop"]');
	await expect(row.locator("[data-machine-version]")).toHaveText("hub 0.3.5");
	await expect(row).toContainText("hub update --version v0.4.0");
});

test("with no machine the card says how to connect one", async ({ page }) => {
	await openSettings(page, []);
	await page.goto("/settings/agent");

	await expect(card(page).getByText("No runner yet.")).toBeVisible();
	await expect(card(page)).toContainText("hub daemon login --server https://hub.acme.test");
});

test("a failed read says so and offers a retry that lists the machines", async ({ page }) => {
	await openSettings(page, []);
	let failing = true;
	await page.route(
		(url) => url.pathname === "/v1/runners",
		(route) =>
			failing
				? route.fulfill({
						status: 500,
						contentType: "application/problem+json",
						json: { type: "about:blank", title: "boom", status: 500, code: "internal" },
					})
				: route.fulfill({ json: { data: [laptop], next_cursor: null } }),
	);
	await page.goto("/settings/agent");

	await expect(card(page).getByText("Couldn't load your agent's runners.")).toBeVisible();
	failing = false;
	await card(page).getByRole("button", { name: "Try again" }).click();
	await expect(card(page).getByRole("listitem")).toHaveCount(1);
	await expect(card(page)).toContainText("hub daemon on anna-mbp");
	await expect(card(page).getByText("Couldn't load your agent's runners.")).toHaveCount(0);
});

test("while the machines load the card says so", async ({ page }) => {
	await openSettings(page, []);
	let release: () => void = () => undefined;
	const gate = new Promise<void>((resolve) => {
		release = resolve;
	});
	await page.route(
		(url) => url.pathname === "/v1/runners",
		async (route) => {
			await gate;
			await route.fulfill({ json: { data: [laptop], next_cursor: null } });
		},
	);
	await page.goto("/settings/agent");

	await expect(card(page).getByText("Loading…")).toBeVisible();
	release();
	await expect(card(page).getByRole("listitem")).toHaveCount(1);
	await expect(card(page).getByText("Loading…")).toHaveCount(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the Your machines card in ${theme}`, async ({ page }) => {
		await openSettings(page, [
			current,
			{ ...outdated, id: "run_srv", name: "anna-server" },
			{ ...current, id: "run_pc", name: "anna-desktop", presence: "offline" },
		]);
		await page.goto("/settings/agent");
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await expect(card(page).locator("[data-machine]")).toHaveCount(3);
		await card(page).screenshot({ path: screenshotPath(`813-your-machines-${theme}.png`) });
	});
}
