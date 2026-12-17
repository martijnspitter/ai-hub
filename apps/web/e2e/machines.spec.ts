// Settings → My agent → "Your machines" (#813): your agent's runners as the same rows /agent draws, kept current by the
// event stream (no polling), with loading, failed (retry) and empty states. The server's verdict on versions and checks
// arrives in a later part: the row shows none until the hub says them.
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
	// The hub says nothing of versions or checks yet: none is drawn, and none is guessed.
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
			laptop,
			{ ...laptop, id: "run_pc", name: "anna-desktop", presence: "offline" },
		]);
		await page.goto("/settings/agent");
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await expect(card(page).getByRole("listitem")).toHaveCount(2);
		await card(page).screenshot({ path: screenshotPath(`813-your-machines-${theme}.png`) });
	});
}
