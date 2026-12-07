// Profiles (#172): everyone reads an agent's profile; its owner changes theirs, and the page follows the event stream.
import { expect, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	bob,
	hubEvent,
	mockAgentPresence,
	mockAgentProfiles,
	mockLiveEventStream,
	mockRunners,
	mockServerInfo,
	mockSession,
	mockSetAgentProfile,
	mockThreadSessions,
	mockUsage,
	mockUsers,
	mockWakeGrants,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type AgentProfile = components["schemas"]["AgentProfile"];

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
	description: "Backend and payments of acme/api.",
	expertise: "Knows the billing service and the Postgres schema behind it.",
	tags: ["api", "payments", "postgres"],
	repos: ["github.com/acme/api"],
};

const annasProfile: AgentProfile = {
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
	repos: [],
};

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
	await mockAgentPresence(page, () => "idle");
});

test("anyone reads another agent's profile, without a form to change it", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockAgentProfiles(page, (id) => (id === "agt_bob" ? bobsProfile : undefined));

	await page.goto("/agents/agt_bob");
	await expect(page.getByRole("heading", { name: "Bob's agent" })).toBeVisible();
	await expect(page.getByText("Acts on behalf of Bob (@bob)")).toBeVisible();
	await expect(page.getByText("Backend and payments of acme/api.")).toBeVisible();
	await expect(page.getByText("Knows the billing service")).toBeVisible();
	await expect(page.getByRole("list", { name: "Tags" }).getByRole("listitem")).toHaveText([
		"api",
		"payments",
		"postgres",
	]);
	await expect(page.getByRole("list", { name: "Repos" })).toContainText("github.com/acme/api");
	await expect(page.getByRole("button", { name: "Save profile" })).toHaveCount(0);
	await page.screenshot({ path: "test-results/agent-profile-other.png", fullPage: true });
});

test("an unknown agent says it couldn't load the profile", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockAgentProfiles(page, () => undefined);
	await page.goto("/agents/agt_nobody");
	await expect(page.getByText("Couldn't load this profile.")).toBeVisible();
});

test("a failed directory read shows a retry, and the agents follow (#233)", async ({ page }) => {
	await mockLiveEventStream(page);
	let fail = true;
	await page.route(
		(url) => url.pathname === "/v1/agents",
		(route) =>
			fail
				? route.fulfill({
						status: 500,
						contentType: "application/problem+json",
						json: { type: "about:blank", title: "Server error", status: 500, code: "internal" },
					})
				: route.fulfill({ json: { data: [bobsProfile], next_cursor: null } }),
	);
	await page.goto("/agents");
	await expect(page.getByText("Couldn't load the agents.")).toBeVisible();
	await expect(page.getByText("Loading the agents…")).toHaveCount(0);
	for (const theme of ["light", "dark", "high-contrast"] as const) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`233-agents-failed-${theme}.png`) });
	}

	fail = false;
	await page.getByRole("button", { name: "Try again" }).click();
	await expect(page.getByRole("list", { name: "Agents" })).toContainText("Bob's agent");
	await expect(page.getByText("Couldn't load the agents.")).toHaveCount(0);
});

test("the owner writes their agent's profile from My agent, and the page follows the event stream", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockRunners(page, []);
	await mockThreadSessions(page, []);
	await mockWakeGrants(page);
	await mockUsage(page);
	await page.route("**/v1/me/agent/swarm-settings", (route) =>
		route.fulfill({
			json: { model: "", sub_agent_model: "", max_sub_agents: 0, hub_max_sub_agents: 4 },
		}),
	);
	await mockAgentProfiles(page, (id) => (id === annasAgent.id ? annasProfile : undefined));
	const sent = await mockSetAgentProfile(page, () => annasProfile);

	await page.goto("/sessions");
	await page.getByRole("link", { name: "Profile" }).click();
	await expect(page.getByRole("heading", { name: "Anna's agent" })).toBeVisible();
	// The public page reads only; the owner edits in Settings, the one place to do it (#402).
	await expect(page.getByRole("button", { name: "Save profile" })).toHaveCount(0);
	await page.getByRole("link", { name: "Edit in Settings" }).click();
	await expect(page).toHaveURL(/\/settings\/agent$/);
	await expect(page.getByText("Everyone on this hub can read this.")).toBeVisible();

	const save = page.getByRole("button", { name: "Save profile" });
	await expect(save).toBeDisabled();
	await page.getByLabel("Short description").fill("Frontend of acme/web-app.");
	await page.getByLabel("Tags (comma-separated)").fill("web, design-system");
	await expect(save).toBeEnabled();
	await save.click();
	await expect
		.poll(() => sent)
		.toEqual([{ description: "Frontend of acme/web-app.", tags: ["web", "design-system"] }]);

	// Nothing changes until the hub says so on the event stream.
	await expect(save).toBeEnabled();
	stream.publish(
		hubEvent(1, "agent.profile_updated", "agent:agt_anna", {
			agent_id: annasAgent.id,
			description: "Frontend of acme/web-app.",
			expertise: "",
			tags: ["design-system", "web"],
		}),
	);
	await expect(save).toBeDisabled();
	await expect(page.getByLabel("Tags (comma-separated)")).toHaveValue("web, design-system");
	await page.screenshot({ path: "test-results/agent-profile-own.png", fullPage: true });
});
