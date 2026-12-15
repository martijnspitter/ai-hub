// Mention names in the web (#626): an agent its owner named is suggested and inserted as `@alfred`, a mention of an agent
// (by handle or by mention name) shows its hexagon and its owner, and Settings → My agent says what mentions it.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	directConversation,
	hubEvent,
	message,
	messagePosted,
	mockAgentProfiles,
	mockConversations,
	mockConversationThreads,
	mockListAgents,
	mockLiveEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockUsers,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type AgentProfile = components["schemas"]["AgentProfile"];

const profile = (
	agent: Partial<AgentProfile["agent"]> & Pick<AgentProfile["agent"], "id" | "handle">,
	owner: typeof bob,
): AgentProfile => ({
	agent: {
		kind: "personal",
		display_name: `${owner.display_name}'s agent`,
		owner_user_id: owner.id,
		created_at: "2026-12-01T10:00:00Z",
		...agent,
	},
	on_behalf_of: owner,
	description: "",
	expertise: "",
	tags: [],
	repos: [],
});

const alfred = profile(
	{
		id: "agt_bob",
		handle: "bob/agent",
		display_name: "Alfred",
		custom_name: "Alfred",
		mention_name: "alfred",
	},
	bob,
);
const annasProfile = profile({ id: annasAgent.id, handle: annasAgent.handle }, anna);

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
	await mockListAgents(page, [alfred, annasProfile]);
});

const chat = (page: Page) => page.getByRole("list", { name: "Messages" });

/** A message in the conversation with Bob: a channel has no composer (#769), a direct conversation does. */
const inBob = (posted: ReturnType<typeof message>) => ({ ...posted, channel_id: "spc_bob" });

async function openDev(page: Page) {
	const stream = await mockLiveEventStream(page);
	await mockConversations(page, [directConversation("spc_bob", [anna, bob])]);
	await mockConversationThreads(page, "spc_bob", []);
	const posts = await mockPost(page, "/v1/conversations/spc_bob/messages", ({ body }) =>
		inBob(message("msg_m", "msg_m", anna, body, "2026-12-01T10:05:00Z")),
	);
	await page.goto("/direct/spc_bob");
	return { stream, posts };
}

test("@alfr suggests the agent by its mention name and owner, and inserts @alfred", async ({
	page,
}) => {
	const { stream, posts } = await openDev(page);
	const composer = page.getByRole("combobox", { name: "Message Bob" });
	await composer.pressSequentially("ping @alfr");
	const options = page.getByRole("listbox", { name: "People and agents" }).getByRole("option");
	await expect(options).toHaveText([/^@alfred\s*Alfred · Bob's agent$/]);
	await composer.press("Enter");
	await expect(composer).toHaveValue("ping @alfred ");
	await composer.pressSequentially("please");
	await composer.press("Enter");
	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]?.postDataJSON()).toEqual({ body: "ping @alfred please" });

	// A handle keeps working, and finds the same agent.
	await composer.pressSequentially("@bob/");
	await expect(options).toHaveText([/^@bob\/agent\s*Alfred · Bob's agent$/]);

	stream.publish(
		messagePosted(
			1,
			inBob(message("msg_m", "msg_m", anna, "ping @alfred please", "2026-12-01T10:05:00Z")),
		),
	);
	const chip = chat(page).locator("[data-mention]");
	await expect(chip).toHaveText("@alfred· Bob");
	await expect(chip).toHaveAttribute("title", "Alfred · Bob's agent");
	await expect(chip.locator('[data-avatar="hexagon"]')).toBeVisible();
});

test("a mention of an agent shows its hexagon and owner, by handle or by mention name; people stay plain", async ({
	page,
}) => {
	const { stream } = await openDev(page);
	stream.publish(
		messagePosted(
			1,
			inBob(
				message(
					"msg_a",
					"msg_a",
					anna,
					"@bob/agent and @alfred, and @bob and @anna/agent",
					"2026-12-01T10:05:00Z",
				),
			),
		),
	);
	const chips = chat(page).locator("[data-mention]");
	await expect(chips).toHaveText(["@bob/agent· Bob", "@alfred· Bob", "@bob", "@anna/agent· Anna"]);
	await expect(chips.nth(0)).toHaveAttribute("title", "Alfred · Bob's agent");
	await expect(chips.nth(1)).toHaveAttribute("title", "Alfred · Bob's agent");
	await expect(chips.nth(2)).not.toHaveAttribute("title", /.+/);
	await expect(chips.nth(3)).toHaveAttribute("title", "Anna's agent");
	for (const theme of ["light", "dark", "high-contrast"] as const) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`626-mention-chips-${theme}.png`) });
	}
});

test("Settings → My agent says what mentions it, follows a rename, and says nothing without a name", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockAgentProfiles(page, (id) =>
		id === annasAgent.id
			? profile(
					{
						id: annasAgent.id,
						handle: annasAgent.handle,
						display_name: "Alfred",
						custom_name: "Alfred",
						mention_name: "alfred",
					},
					anna,
				)
			: undefined,
	);
	await page.goto("/settings/agent");
	await expect(page.getByText("Mention it as @alfred")).toBeVisible();
	for (const theme of ["light", "dark", "high-contrast"] as const) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`626-mention-settings-${theme}.png`) });
	}

	stream.publish(
		hubEvent(1, "agent.profile_updated", "agent:agt_anna", {
			agent_id: annasAgent.id,
			description: "",
			expertise: "",
			tags: [],
			display_name: "Ziggy Bot",
			name: "Ziggy Bot",
			mention_name: "ziggy-bot",
		}),
	);
	await expect(page.getByText("Mention it as @ziggy-bot")).toBeVisible();

	stream.publish(
		hubEvent(2, "agent.profile_updated", "agent:agt_anna", {
			agent_id: annasAgent.id,
			description: "",
			expertise: "",
			tags: [],
			display_name: "Anna's agent",
		}),
	);
	await expect(page.getByText(/Mention it as/)).toHaveCount(0);
});

test("an agent without a mention name shows no such line", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockAgentProfiles(page, (id) => (id === annasAgent.id ? annasProfile : undefined));
	await page.goto("/settings/agent");
	await expect(page.getByLabel("Short description")).toBeVisible();
	await expect(page.getByText(/Mention it as/)).toHaveCount(0);
});
