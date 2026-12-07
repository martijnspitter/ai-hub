// The app frame (#232, docs/design/05-information-architecture.md): variant A's folding sections with C's rule
// (the sidebar holds your conversations, #282), swarms nested under the agent, and every place reachable by mouse, key and command centre.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	directConversation,
	message,
	mockChannels,
	mockChannelThreads,
	mockConversations,
	mockEventStream,
	mockInbox,
	mockListAgents,
	mockOnboarding,
	mockServerInfo,
	mockSession,
	onboardingOf,
	starSpaces,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Swarm = components["schemas"]["Swarm"];
type AgentProfile = components["schemas"]["AgentProfile"];

const channels = ["dev", "ops", "web-app", "design", "release"].map((name) => channel(name));

const swarm = (n: number, state: Swarm["state"] = "working"): Swarm => ({
	id: `swm_${n}`,
	agent: annasAgent,
	title: `Swarm ${n}`,
	channel_id: `spc_swarm${n}`,
	state,
	max_sub_agents: 2,
	key_hash: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
	sub_agents: [],
	created_at: "2026-12-01T10:00:00Z",
	updated_at: "2026-12-01T10:00:00Z",
});

const bobsProfile: AgentProfile = {
	agent: {
		id: "agt_bob",
		kind: "personal",
		handle: "bob/agent",
		display_name: "Bob's agent",
		owner_user_id: bob.id,
		created_at: "2026-12-01T10:00:00Z",
	},
	on_behalf_of: bob,
	description: "Payments and billing",
	expertise: "payments",
	tags: ["payments"],
	repos: ["github.com/acme/api"],
};

async function mockSwarms(page: Page, all: readonly Swarm[]) {
	await page.route(
		(url) => /^\/v1\/swarms\/[^/]+$/.test(url.pathname),
		(route) => {
			const id = new URL(route.request().url()).pathname.split("/").pop();
			const found = all.find((s) => s.id === id);
			return found
				? route.fulfill({ json: found })
				: route.fulfill({ status: 404, json: { status: 404, code: "not_found" } });
		},
	);
	await page.route(
		(url) => url.pathname === "/v1/swarms",
		(route) => {
			const states = new URL(route.request().url()).searchParams.getAll("state");
			const data = all.filter((s) => states.length === 0 || states.includes(s.state));
			return route.fulfill({ json: { data, next_cursor: null } });
		},
	);
}

const levels = (page: Page) => page.getByRole("navigation", { name: "Levels" });
const conversations = (page: Page) => page.getByRole("navigation", { name: "Conversations" });

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, channels);
	// The channel pages the specs open read their threads.
	for (const name of ["dev", "web-app"]) {
		await mockChannelThreads(page, channel(name), []);
	}
	await mockListAgents(page, [bobsProfile]);
	await mockSwarms(page, [1, 2, 3, 4, 5].map((n) => swarm(n)).concat(swarm(6, "stopped")));
});

test("the sidebar lists every channel you are in, alphabetical, with the starred ones pinned first", async ({
	page,
}) => {
	await starSpaces(page, "spc_ops");
	await mockConversations(page, [
		directConversation("spc_dm_bob", [
			bob,
			{ ...bob, id: "usr_anna", handle: "anna", display_name: "Anna" },
		]),
	]);
	await mockInbox(page, []);

	await page.goto("/");

	const nav = conversations(page);
	await expect(nav.getByRole("link", { name: /^#/ })).toHaveText([
		"#ops",
		"#design",
		"#dev",
		"#release",
		"#web-app",
	]);
	await expect(nav.getByRole("link", { name: "Bob" })).toBeVisible();
	// There are no "All …" pages: the sidebar holds them.
	await expect(nav.getByRole("link", { name: /All (channels|direct)/ })).toHaveCount(0);
});

test("a star is local to the browser: starring from the header pins the channel first and survives a reload", async ({
	page,
}) => {
	await page.goto("/channels/web-app");
	const header = page.getByRole("region", { name: "#web-app" });
	await header.getByRole("button", { name: "Star #web-app" }).click();
	await expect(header.getByRole("button", { name: "Unstar #web-app" })).toBeVisible();

	await page.goto("/");
	const links = conversations(page).getByRole("link", { name: /^#/ });
	await expect(links.first()).toHaveText("#web-app");

	await conversations(page).getByRole("button", { name: "Unstar #web-app" }).click();
	await expect(links.last()).toHaveText("#web-app");
});

test("sections fold, and stay folded after a reload", async ({ page }) => {
	await starSpaces(page, "spc_ops");
	await page.goto("/");
	const fold = conversations(page).getByRole("button", { name: "Fold or open Channels" });
	await expect(conversations(page).getByRole("link", { name: "#ops" })).toBeVisible();

	await fold.click();
	await expect(fold).toHaveAttribute("aria-expanded", "false");
	await expect(conversations(page).getByRole("link", { name: "#ops" })).toHaveCount(0);

	await page.reload();
	await expect(
		conversations(page).getByRole("button", { name: "Fold or open Channels" }),
	).toHaveAttribute("aria-expanded", "false");
});

test("live swarms nest under the agent, three then 'n more'", async ({ page }) => {
	await page.goto("/");

	const swarms = levels(page).getByRole("list", { name: "Swarms" });
	await expect(swarms.getByRole("link")).toHaveText(["Swarm 1", "Swarm 2", "Swarm 3"]);
	await expect(swarms.getByRole("link", { name: "Swarm 1" })).toHaveAttribute(
		"href",
		"/swarms/swm_1",
	);
	await levels(page).getByRole("link", { name: "2 more" }).click();
	await expect(page).toHaveURL(/\/swarms$/);
	await expect(page.getByRole("heading", { level: 1, name: "Swarms" })).toBeVisible();
	await expect(page.getByRole("tab", { name: "At work" })).toHaveAttribute("aria-selected", "true");
	const live = page.getByRole("region", { name: "At work" });
	await expect(live.getByRole("link")).toHaveCount(5);
	await page.getByRole("tab", { name: "Archived" }).click();
	await expect(page.getByRole("region", { name: "Archived" }).getByRole("link")).toHaveText([
		/Swarm 6/,
	]);
});

test("Get started is in the sidebar until the checklist is done", async ({ page }) => {
	await mockOnboarding(page, () => onboardingOf(["signed_in"]));
	await page.goto("/inbox");
	await levels(page)
		.getByRole("link", { name: /Get started/ })
		.click();
	await expect(page).toHaveURL(/\/get-started$/);

	await mockOnboarding(page, () =>
		onboardingOf(["signed_in", "hub_login", "runner", "first_message", "first_answer"]),
	);
	await page.goto("/inbox");
	await expect(levels(page).getByRole("link", { name: /Get started/ })).toHaveCount(0);
});

// Every place has a link, a `g` chord and a command centre entry (ADR-0033: nothing exists only in the sidebar).
const places = [
	{
		name: "work in progress",
		url: /\/$/,
		heading: "Work in progress",
		chord: "g w",
		action: "Go to work in progress",
	},
	{ name: "inbox", url: /\/inbox$/, heading: "Inbox", chord: "g i", action: "Go to the inbox" },
	{
		name: "my agent",
		url: /\/me$/,
		heading: "My agent",
		chord: "g a",
		action: "Go to my agent",
	},
	{
		name: "sessions",
		url: /\/sessions$/,
		heading: "Sessions",
		chord: "g x",
		action: "Go to my agent's sessions",
	},
	{
		name: "swarms",
		url: /\/swarms$/,
		heading: "Swarms",
		chord: "g r",
		action: "Go to my agent's swarms",
	},
	{ name: "agents", url: /\/agents$/, heading: "Agents", chord: "g p", action: "Go to the agents" },
] as const;

for (const place of places) {
	test(`${place.name} is reachable by key and by the command centre`, async ({ page }) => {
		await page.goto("/me");
		await expect(page.getByRole("heading", { level: 1, name: "My agent" })).toBeVisible();

		await page.keyboard.press(place.chord.split(" ")[0] ?? "g");
		await page.keyboard.press(place.chord.split(" ")[1] ?? "");
		await expect(page).toHaveURL(place.url);
		await expect(page.getByRole("heading", { level: 1, name: place.heading })).toBeVisible();

		await page.goto("/me");
		await expect(page.getByRole("heading", { level: 1, name: "My agent" })).toBeVisible();
		await page.keyboard.press("Control+k");
		const palette = page.getByRole("dialog", { name: "Command centre" });
		await palette
			.getByRole("combobox", { name: "Search actions, places and messages" })
			.fill(place.action);
		await palette
			.getByRole("option", { name: new RegExp(place.action) })
			.first()
			.click();
		await expect(page).toHaveURL(place.url);
	});
}

const pickers = [
	{ name: "channels", title: "Channels", chord: "g c", action: "Browse, join or create channels" },
	{
		name: "direct",
		title: "New conversation",
		chord: "g d",
		action: "Start a direct conversation",
	},
] as const;

for (const picker of pickers) {
	test(`the ${picker.name} picker opens by key and by the command centre, and Esc closes it`, async ({
		page,
	}) => {
		await page.goto("/me");
		await expect(page.getByRole("heading", { level: 1, name: "My agent" })).toBeVisible();
		const dialog = page.getByRole("dialog", { name: picker.title });

		await page.keyboard.press(picker.chord.split(" ")[0] ?? "g");
		await page.keyboard.press(picker.chord.split(" ")[1] ?? "");
		await expect(dialog).toBeVisible();
		await page.keyboard.press("Escape");
		await expect(dialog).toHaveCount(0);

		await page.keyboard.press("Control+k");
		await page
			.getByRole("dialog", { name: "Command centre" })
			.getByRole("combobox", { name: "Search actions, places and messages" })
			.fill(picker.action);
		await page
			.getByRole("dialog", { name: "Command centre" })
			.getByRole("option", { name: new RegExp(picker.action) })
			.first()
			.click();
		await expect(dialog).toBeVisible();
		await expect(page).toHaveURL(/\/me$/);
	});
}

test("the old list pages lead home", async ({ page }) => {
	await page.goto("/channels");
	await expect(page).toHaveURL(/\/$/);
	await page.goto("/direct");
	await expect(page).toHaveURL(/\/$/);
});

test("the sidebar's links reach their places by mouse", async ({ page }) => {
	await page.goto("/me");
	await levels(page).getByRole("link", { name: "Inbox" }).click();
	await expect(page).toHaveURL(/\/inbox$/);
	await levels(page).getByRole("link", { name: "Work in progress" }).click();
	await expect(page).toHaveURL(/\/$/);
	await levels(page).getByRole("link", { name: "My agent" }).click();
	await expect(page).toHaveURL(/\/me$/);
	await levels(page).getByRole("link", { name: "Sessions" }).click();
	await expect(page).toHaveURL(/\/sessions$/);
	await conversations(page).getByRole("link", { name: "#dev" }).click();
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await page
		.getByRole("navigation", { name: "Places" })
		.getByRole("link", { name: "Agents" })
		.click();
	await expect(page).toHaveURL(/\/agents$/);
	await expect(page.getByRole("list", { name: "Agents" }).getByRole("link")).toHaveText([
		/Bob's agent/,
		"Summary",
	]);
	await page.screenshot({ path: screenshotPath("232-agents-directory.png") });
});

test("the agents directory passes ?expertise= and ?repo= to the hub", async ({ page }) => {
	const queries: string[] = [];
	page.on("request", (request) => {
		const url = new URL(request.url());
		if (url.pathname === "/v1/agents") {
			queries.push(url.search);
		}
	});

	await page.goto("/agents?expertise=payments");

	await expect(page.getByText("Narrowed to: payments.")).toBeVisible();
	expect(queries.some((query) => query.includes("expertise=payments"))).toBe(true);
	await page.getByRole("link", { name: "Show all" }).click();
	await expect(page).toHaveURL(/\/agents$/);
});

test("unread channels are bold with a count, every channel is listed", async ({ page }) => {
	const mention = message("msg_ask", "msg_ask", bob, "@anna a question", "2026-12-01T10:05:00Z");
	await mockInbox(page, [
		{
			id: "inb_1",
			kind: "mention",
			state: "pending",
			recipient: anna,
			message_id: mention.id,
			thread_id: mention.thread_id,
			channel_id: "spc_release",
			message: mention,
			created_at: mention.created_at,
			updated_at: mention.created_at,
		},
	]);
	await page.goto("/");

	const release = conversations(page).getByRole("link", { name: "#release" });
	await expect(release.getByLabel("1 unread")).toBeVisible();
	await expect(conversations(page).getByRole("link", { name: "#dev" })).toBeVisible();
	await expect(release.getByText("#release")).toHaveClass(/font-semibold/);
	await page.screenshot({ path: screenshotPath("232-sidebar-light.png") });
	await page.evaluate(() => {
		document.documentElement.dataset.theme = "dark";
	});
	await page.screenshot({ path: screenshotPath("232-sidebar-dark.png") });
});

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });

/** Runs an action by name from the command centre. */
async function runFromPalette(page: Page, name: RegExp) {
	await page.keyboard.press("Control+k");
	const box = palette(page).getByRole("combobox", { name: "Search actions, places and messages" });
	await expect(box).toBeFocused();
	await palette(page).getByRole("option", { name }).click();
	await expect(palette(page)).toBeHidden();
}

test.describe("/swarms is two tabs (#232)", () => {
	const live = (page: Page) => page.getByRole("tab", { name: "At work" });
	const archived = (page: Page) => page.getByRole("tab", { name: "Archived" });

	test("the tab, the keys 1 and 2 and the command centre each switch it, and the URL says which", async ({
		page,
	}) => {
		await page.goto("/swarms");
		await expect(live(page)).toHaveAttribute("aria-selected", "true");
		const rows = page.getByRole("tabpanel").getByRole("link");
		await expect(rows).toHaveCount(5);
		await expect(rows.first()).toContainText("Swarm 1");

		// Mouse.
		await archived(page).click();
		await expect(page).toHaveURL(/\/swarms\?tab=archived$/);
		await expect(archived(page)).toHaveAttribute("aria-selected", "true");
		await expect(rows).toHaveCount(1);
		await expect(rows.first()).toContainText("Swarm 6");

		// The URL survives a reload.
		await page.reload();
		await expect(archived(page)).toHaveAttribute("aria-selected", "true");

		// Keys.
		await page.keyboard.press("1");
		await expect(page).toHaveURL(/\/swarms$/);
		await expect(live(page)).toHaveAttribute("aria-selected", "true");
		await page.keyboard.press("2");
		await expect(page).toHaveURL(/\/swarms\?tab=archived$/);

		// Command centre.
		await runFromPalette(page, /Show the swarms at work/);
		await expect(page).toHaveURL(/\/swarms$/);
		await runFromPalette(page, /Show the archived swarms/);
		await expect(page).toHaveURL(/\/swarms\?tab=archived$/);
		await page.screenshot({ path: screenshotPath("232-swarms-tabs.png") });
	});

	test("an unknown ?tab= shows the swarms at work", async ({ page }) => {
		await page.goto("/swarms?tab=nope");
		await expect(live(page)).toHaveAttribute("aria-selected", "true");
	});
});

test.describe("/agents filter inputs and summary panel (#232)", () => {
	const carasProfile: AgentProfile = {
		...bobsProfile,
		agent: {
			...bobsProfile.agent,
			id: "agt_cara",
			handle: "cara/agent",
			display_name: "Cara's agent",
		},
		description: "Design systems",
		expertise: "css",
		tags: ["design"],
		repos: [],
	};

	test("the filter inputs change the URL and are filled from it", async ({ page }) => {
		const queries = await mockListAgents(page, [bobsProfile]);
		await page.goto("/agents");
		const form = page.getByRole("search", { name: "Filter the agents" });
		await form.getByRole("textbox", { name: "Expertise" }).fill("payments");
		await form.getByRole("textbox", { name: "Repo" }).fill("acme/api");
		await form.getByRole("button", { name: "Filter" }).click();

		await expect(page).toHaveURL(/\/agents\?expertise=payments&repo=acme%2Fapi$/);
		await expect.poll(() => queries.some((q) => q.includes("expertise=payments"))).toBe(true);
		expect(queries.some((q) => q.includes("repo=acme%2Fapi"))).toBe(true);
		await expect(page.getByText("Narrowed to: payments, acme/api.")).toBeVisible();

		await page.reload();
		await expect(form.getByRole("textbox", { name: "Expertise" })).toHaveValue("payments");
		await expect(form.getByRole("textbox", { name: "Repo" })).toHaveValue("acme/api");

		// Empty fields leave the URL plain.
		await form.getByRole("textbox", { name: "Expertise" }).fill("");
		await form.getByRole("textbox", { name: "Repo" }).fill("");
		await form.getByRole("button", { name: "Filter" }).click();
		await expect(page).toHaveURL(/\/agents$/);
	});

	test("a summary opens in the side panel by mouse and by space, lives in the URL, and Esc closes it", async ({
		page,
	}) => {
		await mockListAgents(page, [bobsProfile, carasProfile]);
		await page.goto("/agents");
		const panel = page.getByRole("complementary", { name: "Summary of Bob's agent" });
		await expect(panel).toHaveCount(0);

		// Mouse.
		await page.getByRole("link", { name: "Summary of Bob's agent" }).click();
		await expect(page).toHaveURL(/\/agents\?panel=agent%3Aagt_bob$/);
		await expect(panel).toContainText("Payments and billing");
		await expect(panel).toContainText("github.com/acme/api");
		await expect(panel.getByRole("link", { name: "Open the profile" })).toHaveAttribute(
			"href",
			"/agents/agt_bob",
		);
		await page.screenshot({ path: screenshotPath("232-agents-panel.png") });

		// The panel survives a reload, and Esc closes it.
		await page.reload();
		await expect(panel).toBeVisible();
		await page.keyboard.press("Escape");
		await expect(page).toHaveURL(/\/agents$/);
		await expect(panel).toHaveCount(0);

		// Keys: j selects the first agent, space shows it, j and space show the next one.
		await page.keyboard.press("j");
		await page.keyboard.press("Space");
		await expect(page).toHaveURL(/panel=agent%3Aagt_bob$/);
		await page.keyboard.press("j");
		await page.keyboard.press("Space");
		await expect(page).toHaveURL(/panel=agent%3Aagt_cara$/);
		await expect(
			page.getByRole("complementary", { name: "Summary of Cara's agent" }),
		).toContainText("Design systems");
		await page.getByRole("link", { name: "Close" }).click();
		await expect(page).toHaveURL(/\/agents$/);
	});

	test("the panel keeps the filter, and an unknown or absent agent shows none", async ({
		page,
	}) => {
		await mockListAgents(page, [bobsProfile]);
		await page.goto("/agents?repo=acme%2Fapi");
		await page.getByRole("link", { name: "Summary of Bob's agent" }).click();
		await expect(page).toHaveURL(/\/agents\?repo=acme%2Fapi&panel=agent%3Aagt_bob$/);
		await page.keyboard.press("Escape");
		await expect(page).toHaveURL(/\/agents\?repo=acme%2Fapi$/);

		await page.goto("/agents?panel=agent%3Aagt_nobody");
		await expect(page.getByRole("link", { name: "Summary of Bob's agent" })).toBeVisible();
		await expect(page.getByRole("complementary", { name: /^Summary of/ })).toHaveCount(0);
		await page.goto("/agents?panel=nope");
		await expect(page.getByRole("complementary", { name: /^Summary of/ })).toHaveCount(0);
	});
});

// The remaining lists on the catalog's rows (#233): j/k moves the selection, enter opens the row.
const selectedRow = (page: Page) => page.locator('[aria-current="true"]');

test("the swarm list has keyboard selection: j and k move it, enter opens the swarm", async ({
	page,
}) => {
	await page.goto("/swarms");
	const rows = page.getByRole("tabpanel").getByRole("listitem");
	await expect(rows).toHaveCount(5);
	await page.keyboard.press("j");
	await expect(selectedRow(page)).toContainText("Swarm 1");
	await page.keyboard.press("j");
	await expect(selectedRow(page)).toContainText("Swarm 2");
	await page.keyboard.press("k");
	await expect(selectedRow(page)).toContainText("Swarm 1");
	await page.keyboard.press("j");
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/swarms\/swm_2$/);
});

test("the agents directory has keyboard selection: j and k move it, enter opens the agent", async ({
	page,
}) => {
	await mockListAgents(page, [
		bobsProfile,
		{ ...bobsProfile, agent: { ...bobsProfile.agent, id: "agt_cy", display_name: "Cy's agent" } },
	]);
	await page.goto("/agents");
	await expect(page.getByRole("list", { name: "Agents" }).getByRole("listitem")).toHaveCount(2);
	await page.keyboard.press("j");
	await expect(selectedRow(page)).toContainText("Bob's agent");
	await page.keyboard.press("j");
	await expect(selectedRow(page)).toContainText("Cy's agent");
	await page.keyboard.press("k");
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/agents\/agt_bob$/);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`screenshots of the swarm list and the agents directory (${theme})`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await page.goto("/swarms");
		await expect(page.getByRole("tabpanel").getByRole("listitem")).toHaveCount(5);
		await page.keyboard.press("j");
		await page.screenshot({ path: screenshotPath(`233-swarm-list-${theme}.png`) });
		await page.goto("/agents");
		await expect(page.getByRole("list", { name: "Agents" }).getByRole("listitem")).toHaveCount(1);
		await page.keyboard.press("j");
		await page.screenshot({ path: screenshotPath(`233-agents-directory-${theme}.png`) });
	});
}
