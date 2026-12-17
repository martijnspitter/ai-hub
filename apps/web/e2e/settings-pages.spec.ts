// Every settings page is a SettingsPage of SettingsCards on a full-width grid (#802): small cards two per row on a
// wide page, tables and lists wide, one column on a phone. A screenshot of every tab in light, dark and high contrast,
// at a desktop width and on a phone (review material, in apps/web/screenshots/).
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	auditEvent,
	bob,
	bootstrapExample,
	githubConnection,
	mockAuditLog,
	mockConnectionsAdmin,
	mockEventStream,
	mockHubExtensionsAdmin,
	mockMembersAdmin,
	mockOrgRepoAdmin,
	mockRunnerPlacements,
	mockRunners,
	mockServerInfo,
	mockSession,
	mockUsage,
	noUsage,
	orgRepo,
	usageTotals,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Runner = components["schemas"]["Runner"];
type HubExtension = components["schemas"]["HubExtension"];
type Usage = components["schemas"]["Usage"];

const themes = ["light", "dark", "high-contrast"] as const;
const tabs = [
	["profile", "Profile"],
	["appearance", "Appearance"],
	["notifications", "Notifications"],
	["agent", "Agent"],
	["repos", "Repos"],
	["commands", "Commands"],
	["connections", "Connections"],
	["members", "Members"],
	["about", "About"],
	["audit", "Audit log"],
] as const;

const webApp = "github.com/acme/web-app";
const api = "github.com/acme/api";
const cleo = { type: "user", id: "usr_cleo", handle: "cleo", display_name: "Cleo" } as const;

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

const extensions: HubExtension[] = [
	{
		id: "hub",
		name: "Hub",
		version: "1.2.0",
		default: true,
		commands: [
			{
				id: "standup",
				kind: "prompt",
				title: "Write my standup",
				description: "Three lines on what my agent's threads did.",
				effects: "read",
				args: [],
				prompt: "Write three lines on what your threads did.",
				enabled: true,
			},
		],
	},
	{
		id: "acme-oncall",
		name: "On-call",
		version: "1.0.0",
		default: false,
		offered_by: bootstrapExample.me.user.id,
		offered_at: "2026-12-15T09:00:00Z",
		commands: [
			{
				id: "handover",
				kind: "prompt",
				title: "Write the on-call handover",
				description: "What happened this week, what is still open.",
				effects: "read",
				args: [],
				prompt: "Write the handover.",
				enabled: false,
			},
		],
	},
];

const usage: Usage = {
	...noUsage,
	total: usageTotals({ turns: 6, cost_usd: 0.84 }),
	by_day: [{ day: "2026-12-05", ...usageTotals({ turns: 4, cost_usd: 0.84 }) }],
};

/** The hub with something on every tab, as an admin, then the tab. */
async function openTab(page: Page, tab: string, size: { width: number; height: number }) {
	await page.setViewportSize(size);
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await page.route(
		(url) => url.pathname === "/v1/me/push",
		(route) => route.fulfill({ json: { enabled: true, public_key: "example-public-key" } }),
	);
	await page.route("**/v1/me/agent/swarm-settings", (route) =>
		route.fulfill({
			json: {
				model: "claude-opus-4-5",
				sub_agent_model: "",
				max_sub_agents: 4,
				hub_max_sub_agents: 8,
			},
		}),
	);
	await mockRunners(page, [laptop]);
	await mockRunnerPlacements(page, {
		run_laptop: [
			{
				repo_id: "repo_web-app",
				repo: webApp,
				mode: "automatic",
				folder: null,
				check: null,
				checked_at: null,
			},
			{
				repo_id: "repo_api",
				repo: api,
				mode: "automatic",
				folder: null,
				check: null,
				checked_at: null,
			},
		],
	});
	await mockOrgRepoAdmin(page, {
		repos: [orgRepo(webApp, "Web app"), orgRepo(api, "API")],
		suggestions: [{ remote: "github.com/acme/docs", reported_by: [bob] }],
	});
	await mockUsage(page, () => usage);
	await mockHubExtensionsAdmin(page, extensions);
	await mockConnectionsAdmin(page, [githubConnection()]);
	await mockMembersAdmin(page, [
		{ ...user(anna), role: "admin" as const, email: "anna@acme.test" },
		user(bob),
		{ ...user(cleo), deactivated_at: "2026-12-10T08:00:00Z" },
	]);
	await mockAuditLog(page, [
		auditEvent(3, "token.issued", { token_kind: "agent", user_id: "usr_bob" }),
		auditEvent(2, "user.role_changed", { user_id: "usr_bob", role: "admin" }),
		auditEvent(1, "runner.registered", { runner_id: "run_1" }),
	]);
	await page.goto(`/settings/${tab}`);
}

/** The cards at the top of the page's grid, wherever the feature's view wrapped them. */
const topCards = (page: Page) =>
	page.locator("[data-settings-page] section[aria-labelledby]:not(section section)");

async function shootThemes(page: Page, name: string) {
	for (const theme of themes) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await page.screenshot({ path: screenshotPath(`802-settings-${name}-${theme}.png`) });
	}
}

for (const [tab, heading] of tabs) {
	test(`settings ${tab}: full width cards on a desktop, in three themes`, async ({ page }) => {
		await openTab(page, tab, { width: 1440, height: 1600 });
		await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
		const cards = topCards(page);
		await expect(cards.first()).toBeVisible();
		const count = await cards.count();
		expect(count).toBeGreaterThan(0);
		const pageBox = await page.locator("[data-settings-page]").boundingBox();
		const mainBox = await page.locator("main").boundingBox();
		// Full width: the page fills the main area (less its padding), no longer a 48rem column.
		expect(pageBox?.width).toBeGreaterThan(768);
		expect(pageBox?.width).toBeGreaterThan((mainBox?.width ?? 0) - 64);
		for (const card of await cards.all()) {
			const box = await card.boundingBox();
			expect(box?.x).toBeGreaterThanOrEqual(pageBox?.x ?? 0);
			if ((await card.getAttribute("data-wide")) !== null) {
				// A wide card spans the whole row.
				expect(box?.width).toBeCloseTo(pageBox?.width ?? 0, 0);
			} else {
				expect(box?.width).toBeLessThan((pageBox?.width ?? 0) * 0.6);
			}
		}
		await shootThemes(page, `${tab}-desktop`);
	});

	test(`settings ${tab}: one column on a phone, in three themes`, async ({ page }) => {
		await openTab(page, tab, { width: 390, height: 1800 });
		await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
		const cards = topCards(page);
		await expect(cards.first()).toBeVisible();
		const pageBox = await page.locator("[data-settings-page]").boundingBox();
		// One column: every card is as wide as the page, the cards stacked, and nothing scrolls sideways.
		for (const card of await cards.all()) {
			const box = await card.boundingBox();
			expect(box?.width).toBeCloseTo(pageBox?.width ?? 0, 0);
			expect(box?.x).toBeCloseTo(pageBox?.x ?? 0, 0);
		}
		const overflow = await page.evaluate(
			() => document.documentElement.scrollWidth - document.documentElement.clientWidth,
		);
		expect(overflow).toBeLessThanOrEqual(0);
		await shootThemes(page, `${tab}-phone`);
	});
}

test("small cards sit two per row from a 1280px window, one below it", async ({ page }) => {
	await openTab(page, "agent", { width: 1280, height: 1400 });
	const profile = page.getByRole("region", { name: "Edit your profile" });
	const swarms = page.getByRole("region", { name: "Swarm settings" });
	await expect(profile).toBeVisible();
	const [one, two] = await Promise.all([profile.boundingBox(), swarms.boundingBox()]);
	expect(two?.y).toBe(one?.y);
	expect(two?.x).toBeGreaterThan((one?.x ?? 0) + (one?.width ?? 0) - 1);
	// The wide cards (placements, usage) are under them, across both columns.
	const placements = await page.getByTestId("placements").boundingBox();
	expect(placements?.y).toBeGreaterThan((one?.y ?? 0) + (one?.height ?? 0) - 1);
	expect(placements?.width).toBeCloseTo((two?.x ?? 0) + (two?.width ?? 0) - (one?.x ?? 0), 0);

	await page.setViewportSize({ width: 1180, height: 1400 });
	await expect
		.poll(async () => {
			const [top, below] = await Promise.all([profile.boundingBox(), swarms.boundingBox()]);
			return (below?.y ?? 0) - ((top?.y ?? 0) + (top?.height ?? 0));
		})
		.toBeGreaterThanOrEqual(0);
});
