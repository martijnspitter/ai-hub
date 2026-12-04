// Handoffs in the web (#187, glossary: Handoff): "Hand off" in a channel's thread asks another person's agent to take
// on work, picked from the agents' profiles; the hub's handoff@1 card then shows where it stands and is updated in place.
import { expect, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	messageCardUpdated,
	mockChannels,
	mockChannelThreads,
	mockCreateHandoff,
	mockListAgents,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";

type Card = components["schemas"]["Card"];
type AgentProfile = components["schemas"]["AgentProfile"];

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	anna,
	"The billing UI needs a retry column.",
	"2026-12-01T10:05:00Z",
);
const bobsAgent = {
	type: "agent",
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Bob's agent",
	on_behalf_of: bob,
} as const;

const profile = (
	agent: { id: string; handle: string; display_name: string },
	owner: typeof anna | typeof bob,
	description: string,
): AgentProfile => ({
	agent: {
		id: agent.id,
		kind: "personal",
		handle: agent.handle,
		display_name: agent.display_name,
		owner_user_id: owner.id,
		created_at: "2026-12-01T10:00:00Z",
	},
	on_behalf_of: owner,
	description,
	expertise: "",
	tags: ["api", "payments"],
	repos: ["github.com/acme/api"],
});

function handoffCard(data: Record<string, unknown>): Card {
	return {
		type: "handoff",
		version: 1,
		data: {
			handoff_id: "hnd_1",
			state: "requested",
			what: "Add the retry column and expose it in GET /v1/invoices.",
			repo: "github.com/acme/api",
			requester: { id: anna.id, handle: anna.handle, display_name: anna.display_name },
			agent: { id: bobsAgent.id, handle: bobsAgent.handle, display_name: bobsAgent.display_name },
			...data,
		},
		text: "Handoff · requested",
	} as Card;
}

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
});

test("Anna hands work off from a thread: she picks Bob's agent from the profiles, never her own", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await mockListAgents(page, [
		profile(annasAgent, anna, "Anna's own agent."),
		profile(bobsAgent, bob, "Backend and payments of acme/api."),
	]);
	const sent = await mockCreateHandoff(page);
	await page.goto("/channels/dev/threads/msg_root");

	const panel = page.getByRole("region", { name: "Thread" });
	await panel.getByRole("button", { name: "Hand off" }).click();
	const form = panel.getByRole("form", { name: "Hand off work" });
	const agent = form.getByRole("combobox", { name: "Agent" });
	await expect(agent).toHaveText("Choose an agent");
	await agent.click();
	await expect(page.getByRole("option")).toHaveText(["Bob's agent (@bob/agent)"]);
	await page.keyboard.press("Escape");
	const send = form.getByRole("button", { name: "Ask" });
	await expect(send).toBeDisabled();

	await agent.click();
	await page.getByRole("option", { name: "Bob's agent (@bob/agent)" }).click();
	await expect(form).toContainText("Accepted by Bob");
	await expect(form).toContainText("Backend and payments of acme/api.");
	await expect(form).toContainText("Repos: github.com/acme/api");
	await expect(send).toBeDisabled();
	await form
		.getByLabel("What should it do?")
		.fill("Add the retry column and expose it in the API.");
	await form.getByLabel("Repo (optional)").fill("github.com/acme/api");
	await page.screenshot({ path: "test-results/handoff-request-form.png", fullPage: true });
	await expect(send).toBeEnabled();
	await send.click();

	await expect.poll(() => sent.length).toBe(1);
	expect(sent[0]).toEqual({
		agent: "bob/agent",
		thread_id: "msg_root",
		what: "Add the retry column and expose it in the API.",
		repo: "github.com/acme/api",
	});
	await expect(form).toHaveCount(0);
});

test("a refused handoff keeps the form and says why", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockListAgents(page, [profile(bobsAgent, bob, "Backend.")]);
	await mockCreateHandoff(page, () => ({
		problem: {
			type: "about:blank",
			title: "Bad request",
			status: 400,
			code: "invalid_handoff_what",
			hint: "Describe the work.",
		},
	}));
	await page.goto("/channels/dev/threads/msg_root");

	const panel = page.getByRole("region", { name: "Thread" });
	await panel.getByRole("button", { name: "Hand off" }).click();
	const form = panel.getByRole("form", { name: "Hand off work" });
	await form.getByRole("combobox", { name: "Agent" }).click();
	await page.getByRole("option", { name: "Bob's agent (@bob/agent)" }).click();
	await form.getByLabel("What should it do?").fill("Do it");
	await form.getByRole("button", { name: "Ask" }).click();

	await expect(form.getByRole("alert")).toContainText("Couldn't ask this agent");
	await expect(form.getByLabel("What should it do?")).toHaveValue("Do it");
});

test("the handoff's card follows it in place: requested, accepted, working, done with its pull request", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const posted = {
		...message("msg_card", "msg_root", { ...annasAgent }, "Handoff", "2026-12-01T10:06:00Z"),
		cards: [handoffCard({})],
	};
	await mockThread(page, thread(root, 1, posted.created_at), [root, posted]);
	await page.goto("/channels/dev/threads/msg_root");

	const handoff = page.getByRole("region", { name: "Handoff" }).first();
	await expect(handoff).toContainText("Anna asks Bob's agent");
	await expect(handoff).toContainText("Waiting for the owner");
	await expect(handoff).toContainText("Repo: github.com/acme/api");
	await expect(handoff.getByRole("button")).toHaveCount(0);
	await page.screenshot({ path: "test-results/handoff-card-requested.png", fullPage: true });

	const update = (seq: number, version: number, data: Record<string, unknown>) =>
		stream.publish(
			messageCardUpdated(
				seq,
				{ ...posted, cards: [handoffCard(data)], version },
				anna,
				"2026-12-01T10:30:00Z",
			),
		);
	update(1, 2, { state: "accepted", mode: "work" });
	await expect(handoff).toContainText("Accepted");
	await expect(handoff).toContainText("Work");
	await expect(handoff.getByRole("listitem").filter({ hasText: "Accepted" })).toHaveAttribute(
		"aria-current",
		"step",
	);

	update(2, 3, { state: "working", mode: "work" });
	await expect(handoff.getByRole("listitem").filter({ hasText: "Working" })).toHaveAttribute(
		"aria-current",
		"step",
	);

	update(3, 4, {
		state: "done",
		mode: "work",
		pr_url: "https://github.com/acme/api/pull/9",
		summary: "Added the column.",
	});
	await expect(handoff).toContainText("Added the column.");
	await expect(handoff.getByRole("link", { name: "Pull request" })).toHaveAttribute(
		"href",
		"https://github.com/acme/api/pull/9",
	);
	await page.screenshot({ path: "test-results/handoff-card-done.png", fullPage: true });
});

test("a pull request that isn't http(s) is not a link", async ({ page }) => {
	await mockLiveEventStream(page);
	const posted = {
		...message("msg_card", "msg_root", annasAgent, "Handoff", "2026-12-01T10:06:00Z"),
		cards: [
			handoffCard({ state: "done", mode: "work", pr_url: "javascript:alert(1)", summary: "Done." }),
		],
	};
	await mockThread(page, thread(root, 1, posted.created_at), [root, posted]);
	await page.goto("/channels/dev/threads/msg_root");
	const handoff = page.getByRole("region", { name: "Handoff" }).first();
	await expect(handoff).toContainText("Done.");
	await expect(handoff.getByRole("link")).toHaveCount(0);
});
