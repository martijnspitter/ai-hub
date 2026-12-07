// Names (#402, #410): you change your own display name in Settings → Profile, your agent's name and profile in
// Settings → My agent. A named agent is shown with the Agent badge and "on behalf of" its owner; every name follows the
// event stream. Nothing changes until the hub says so on it.
import { expect, type Page, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	bob,
	bootstrapExample,
	channel,
	hubEvent,
	message,
	mockAgentProfiles,
	mockChannels,
	mockChannelThreads,
	mockGetMe,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockSetAgentProfile,
	mockSetMe,
	mockThread,
	mockUsage,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type AgentProfile = components["schemas"]["AgentProfile"];
type Actor = components["schemas"]["Actor"];

const annasProfile: AgentProfile = {
	agent: bootstrapExample.me.agent,
	on_behalf_of: anna,
	description: "",
	expertise: "",
	tags: [],
	repos: [],
};

const bobsAgent: Actor = {
	type: "agent",
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Ziggy",
	on_behalf_of: bob,
};
const bobsProfile: AgentProfile = {
	agent: {
		id: "agt_bob",
		kind: "personal",
		handle: "bob/agent",
		display_name: "Ziggy",
		custom_name: "Ziggy",
		owner_user_id: bob.id,
		created_at: "2026-12-01T10:00:00Z",
	},
	on_behalf_of: bob,
	description: "Backend and payments.",
	expertise: "",
	tags: [],
	repos: [],
};

const themes = ["light", "dark", "high-contrast"] as const;
async function shoot(page: Page, name: string) {
	for (const theme of themes) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`410-${name}-${theme}.png`) });
	}
}

const commands = (page: Page) =>
	page.evaluate(() => (window as unknown as { __hubCommands: string[] }).__hubCommands);

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockUsage(page);
	await page.route("**/v1/me/agent/swarm-settings", (route) =>
		route.fulfill({
			json: { model: "", sub_agent_model: "", max_sub_agents: 0, hub_max_sub_agents: 4 },
		}),
	);
});

test("Settings → My agent saves the name and the profile, and follows the event stream", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockSession(page);
	await mockAgentProfiles(page, (id) => (id === annasAgent.id ? annasProfile : undefined));
	const sent = await mockSetAgentProfile(page, () => annasProfile);

	await page.goto("/settings/agent");
	await expect(page.getByRole("heading", { level: 1, name: "My agent" })).toBeVisible();
	const save = page.getByRole("button", { name: "Save profile" });
	await expect(save).toBeDisabled();
	// An empty name shows the derived one as its placeholder.
	await expect(page.getByLabel(/^Name/)).toHaveAttribute("placeholder", "Anna's agent");
	await expect(page.getByRole("link", { name: "See how others see it" })).toHaveAttribute(
		"href",
		"/agents/agt_anna",
	);

	await page.getByLabel(/^Name/).fill("Ziggy");
	await page.getByLabel("Short description").fill("Frontend of acme/web-app.");
	await save.click();
	await expect
		.poll(() => sent)
		.toEqual([{ name: "Ziggy", description: "Frontend of acme/web-app." }]);
	await expect.poll(() => commands(page)).toContain("set_agent_profile");

	// Nothing changes until the hub says so.
	await expect(page.getByRole("navigation", { name: "Levels" })).toHaveCount(0);
	stream.publish(
		hubEvent(1, "agent.profile_updated", "agent:agt_anna", {
			agent_id: annasAgent.id,
			description: "Frontend of acme/web-app.",
			expertise: "",
			tags: [],
			display_name: "Ziggy",
			name: "Ziggy",
		}),
	);
	await expect(save).toBeDisabled();
	await expect(page.getByLabel(/^Name/)).toHaveValue("Ziggy");
	await shoot(page, "my-agent");

	// Emptying the name returns to the derived one.
	await page.getByLabel(/^Name/).fill("");
	await save.click();
	await expect.poll(() => sent.length).toBe(2);
	expect(sent[1]).toEqual({ name: "" });
});

test("a name another person or agent has shows the hub's hint at the name field", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await mockSession(page);
	await mockAgentProfiles(page, (id) => (id === annasAgent.id ? annasProfile : undefined));
	await page.route("**/v1/me/agent/profile", (route) =>
		route.fulfill({
			status: 409,
			contentType: "application/problem+json",
			json: {
				type: "about:blank",
				title: "name taken",
				status: 409,
				code: "name_taken",
				hint: "Ziggy is Bob's agent. Pick a name nobody else has.",
			},
		}),
	);
	await page.goto("/settings/agent");
	await page.getByLabel(/^Name/).fill("Ziggy");
	await page.getByRole("button", { name: "Save profile" }).click();
	await expect(
		page.getByRole("region", { name: "Edit your profile" }).getByRole("alert"),
	).toBeVisible();
	await expect(page.getByLabel(/^Name/)).toHaveValue("Ziggy");
	await shoot(page, "name-taken");

	// Typing again takes the message away.
	await page.getByLabel(/^Name/).fill("Zigg");
	await expect(
		page.getByRole("region", { name: "Edit your profile" }).getByRole("alert"),
	).toHaveCount(0);
});

test("Settings → Profile changes your display name with your version, and shows the handle as fixed", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockSession(page);
	const sent = await mockSetMe(page);

	await page.goto("/settings/profile");
	await expect(page.getByText("Your handle can't be changed")).toBeVisible();
	await expect(page.getByRole("region", { name: "Profile" })).toContainText("@anna");
	const save = page.getByRole("button", { name: "Save name" });
	await expect(save).toBeDisabled();
	await page.getByLabel("Display name").fill("Anna de Vries");
	await save.click();
	// No `version` in the bootstrap example reads as the first.
	await expect.poll(() => sent).toEqual([{ display_name: "Anna de Vries", ifMatch: '"1"' }]);

	// The name follows the event; so does your agent's derived name.
	await expect(
		page.getByRole("region", { name: "Profile" }).getByText("Anna", { exact: true }),
	).toBeVisible();
	stream.publish(
		hubEvent(1, "user.profile_updated", "user:usr_anna", {
			user_id: anna.id,
			display_name: "Anna de Vries",
		}),
	);
	await expect(
		page.getByRole("region", { name: "Profile" }).getByText("Anna de Vries", { exact: true }),
	).toBeVisible();
	await expect(save).toBeDisabled();

	// The next change carries the version that event made.
	await page.getByLabel("Display name").fill("Anna V.");
	await save.click();
	await expect.poll(() => sent.length).toBe(2);
	expect(sent[1]?.ifMatch).toBe('"2"');
	await shoot(page, "profile");
});

test("a stale version reloads you and says so", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockSession(page);
	const changed = {
		...bootstrapExample.me,
		user: { ...bootstrapExample.me.user, display_name: "Anna Elsewhere", version: 5 },
	};
	const reads = await mockGetMe(page, () => changed);
	const sent = await mockSetMe(page, () => ({
		problem: {
			type: "about:blank",
			title: "Precondition failed",
			status: 412,
			code: "user_version_mismatch",
			hint: "Read your profile again.",
		},
	}));

	await page.goto("/settings/profile");
	await page.getByLabel("Display name").fill("Anna de Vries");
	await page.getByRole("button", { name: "Save name" }).click();
	await expect.poll(() => reads.count).toBe(1);
	await expect(
		page.getByRole("alert").filter({ hasText: "so it was reloaded" }).first(),
	).toBeVisible();
	// The name you typed gives way to the one the hub holds.
	await expect(page.getByLabel("Display name")).toHaveValue("Anna Elsewhere");

	// And the next save carries the version it read.
	await page.getByLabel("Display name").fill("Anna E.");
	await page.getByRole("button", { name: "Save name" }).click();
	await expect.poll(() => sent.length).toBe(2);
	expect(sent[1]?.ifMatch).toBe('"5"');
	await shoot(page, "profile-reloaded");
});

test("a thread shows a named agent with the Agent badge and who it acts for, and a rename follows live", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockSession(page);
	const dev = channel("dev");
	const root = message("msg_1", "msg_1", bob, "Who takes the mapper?", "2026-12-01T10:00:00Z");
	const reply = message("msg_2", "msg_1", bobsAgent, "I will.", "2026-12-01T10:05:00Z");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 1, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(root, 1, "2026-12-01T10:05:00Z"), [root, reply]);

	await page.goto("/channels/dev/threads/msg_1");
	const pane = page.getByRole("region", { name: "Thread" });
	const article = pane.getByRole("article", { name: "Ziggy · on behalf of Bob" });
	await expect(article).toBeVisible();
	await expect(article.getByText("Agent", { exact: true })).toBeVisible();
	await expect(article).toContainText("on behalf of Bob");
	await shoot(page, "thread-named-agent");

	// Bob renames himself, then names the agent again: the author lines follow, with no read.
	stream.publish(
		hubEvent(1, "user.profile_updated", "user:usr_bob", {
			user_id: bob.id,
			display_name: "Robert",
		}),
	);
	await expect(pane.getByRole("article", { name: "Ziggy · on behalf of Robert" })).toBeVisible();
	await expect(pane.getByRole("article", { name: "Robert", exact: true })).toBeVisible();
	stream.publish(
		hubEvent(2, "agent.profile_updated", "agent:agt_bob", {
			agent_id: "agt_bob",
			description: "",
			expertise: "",
			tags: [],
			display_name: "Zed",
			name: "Zed",
		}),
	);
	await expect(pane.getByRole("article", { name: "Zed · on behalf of Robert" })).toBeVisible();
});

test("your own sidebar still says My agent, with its name as a subtitle", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockSession(page, {
		...bootstrapExample,
		me: {
			...bootstrapExample.me,
			agent: { ...bootstrapExample.me.agent, display_name: "Ziggy", custom_name: "Ziggy" },
		},
	});
	await page.goto("/inbox");
	const nav = page.getByRole("link", { name: /My agent/ });
	await expect(nav).toContainText("My agent");
	await expect(nav).toContainText("Ziggy");
});

test("the profile page offers Edit in Settings to the owner only", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockSession(page);
	await mockAgentProfiles(page, (id) =>
		id === annasAgent.id ? annasProfile : id === "agt_bob" ? bobsProfile : undefined,
	);

	await page.goto("/agents/agt_bob");
	await expect(page.getByRole("heading", { name: "Ziggy" })).toBeVisible();
	await expect(page.getByText("Acts on behalf of Bob (@bob)")).toBeVisible();
	await expect(page.getByRole("link", { name: "Edit in Settings" })).toHaveCount(0);
	await expect(page.getByRole("button", { name: "Save profile" })).toHaveCount(0);

	await page.goto("/agents/agt_anna");
	await expect(page.getByRole("heading", { name: "Anna's agent" })).toBeVisible();
	await expect(page.getByRole("link", { name: "Edit in Settings" })).toHaveAttribute(
		"href",
		"/settings/agent",
	);
	await expect(page.getByRole("button", { name: "Save profile" })).toHaveCount(0);
	await shoot(page, "profile-page");
});
