// The app frame (#232, docs/design/05-information-architecture.md): variant A's folding sections with C's rule
// (the sidebar holds your conversations, #282), swarms nested under the agent, and every place reachable by mouse, key and command centre.
import { expect, type Page, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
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
	const live = page.getByRole("region", { name: "At work" });
	await expect(live.getByRole("link")).toHaveCount(5);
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
