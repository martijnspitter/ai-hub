// Handoffs in the web (#187, glossary: Handoff): "Hand off" in a channel's thread asks another person's agent to take
// on work: the agent is picked first in the command centre (`handoff.agent`, #449), then the form (a dialog) says what to do; the hub's handoff@1 card then shows where it stands and is updated in place.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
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
import { editorIn, expectRich, listCodeAndLink, mod, writeListCodeAndLink } from "./markdown-field";
import { screenshotPath } from "./screenshots";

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
	expertise = "",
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
	expertise,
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

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
const box = (page: Page) =>
	palette(page).getByRole("combobox", { name: "Search actions and places" });
const rows = (page: Page) => palette(page).getByRole("listbox").getByRole("option");
const breadcrumb = (page: Page) => palette(page).getByText("Hand off to", { exact: true });
const detail = (page: Page) => palette(page).getByRole("region", { name: "The agent" });
const form = (page: Page) => page.getByRole("dialog", { name: "Hand off work" });

const zoesAgent = {
	id: "agt_zoe",
	handle: "zoe/agent",
	display_name: "Zoe's agent",
};
const zoe = { ...bob, id: "usr_zoe", handle: "zoe", display_name: "Zoe" };

async function listAgents(page: Page) {
	await mockLiveEventStream(page);
	await mockListAgents(page, [
		profile(annasAgent, anna, "Anna's own agent.", "Anna's own."),
		profile(bobsAgent, bob, "Backend of acme/api.", "Payments and invoices"),
		profile(zoesAgent, zoe, "Design systems.", "Frontend and design tokens"),
	]);
}

async function openView(page: Page) {
	await page.goto("/channels/dev/threads/msg_root");
	const panel = page.getByRole("region", { name: "Thread" });
	await panel.getByRole("button", { name: "Hand off" }).click();
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toBeFocused();
}

test.describe("on a wide screen", () => {
	test.beforeEach(async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
	});

	test("Hand off in a thread's header opens the agent view: other people's agents, expertise as the hint, never your own", async ({
		page,
	}) => {
		await listAgents(page);
		await openView(page);
		await expect(rows(page)).toHaveText([
			/Bob's agent\s*Payments and invoices/,
			/Zoe's agent\s*Frontend and design tokens/,
		]);
	});

	test("the command centre offers it in a channel's thread", async ({ page }) => {
		await listAgents(page);
		await page.goto("/channels/dev/threads/msg_root");
		await expect(page.getByRole("region", { name: "Thread" })).toBeVisible();
		await page.keyboard.press("Control+k");
		await page.keyboard.type("hand off");
		await palette(page)
			.getByRole("option", { name: /Hand off a thread…/ })
			.first()
			.click();
		await expect(breadcrumb(page)).toBeVisible();
		await expect(rows(page)).toHaveCount(2);
	});

	test("typing an expertise word filters, and the detail pane shows the profile", async ({
		page,
	}) => {
		await listAgents(page);
		await openView(page);
		await page.keyboard.type("tokens");
		await expect(rows(page)).toHaveText([/Zoe's agent/]);
		await expect(detail(page)).toContainText("Accepted by Zoe");
		await expect(detail(page)).toContainText("Frontend and design tokens");
		await expect(detail(page)).toContainText("Design systems.");
		await expect(detail(page)).toContainText("github.com/acme/api");
	});

	test("↵ opens the form with that agent as fixed text; sending asks that agent", async ({
		page,
	}) => {
		await listAgents(page);
		const sent = await mockCreateHandoff(page);
		await openView(page);
		await page.keyboard.type("payments");
		await expect(rows(page)).toHaveText([/Bob's agent/]);
		await page.keyboard.press("Enter");

		await expect(palette(page)).toBeHidden();
		await expect(form(page)).toBeVisible();
		await expect(form(page).getByTestId("handoff-agent")).toHaveText("Bob's agent (@bob/agent)");
		await expect(form(page).getByRole("combobox")).toHaveCount(0);
		const send = form(page).getByRole("button", { name: "Ask" });
		await expect(send).toBeDisabled();
		await form(page)
			.getByLabel("What should it do?")
			.fill("Add the retry column and expose it in the API.");
		await form(page).getByLabel("Repo (optional)").fill("github.com/acme/api");
		await expect(send).toBeEnabled();
		await send.click();

		await expect.poll(() => sent.length).toBe(1);
		expect(sent[0]).toEqual({
			agent: "bob/agent",
			thread_id: "msg_root",
			what: "Add the retry column and expose it in the API.",
			repo: "github.com/acme/api",
		});
		await expect(form(page)).toHaveCount(0);
	});

	test("⌘K offers the agent's profile", async ({ page }) => {
		await listAgents(page);
		await openView(page);
		await page.keyboard.press("ControlOrMeta+k");
		const actions = page.getByRole("menu", { name: "Actions for this result" });
		await expect(actions.getByRole("menuitem")).toHaveText([
			/Hand off to this agent/,
			/Open profile/,
		]);
		await actions.getByRole("menuitem", { name: "Open profile" }).click();
		await expect(page).toHaveURL(/\/agents\/agt_bob$/);
	});

	test("Esc goes back to the root, and again leaves the command centre, back to the thread", async ({
		page,
	}) => {
		await listAgents(page);
		await openView(page);
		await page.keyboard.press("Escape");
		await expect(breadcrumb(page)).toBeHidden();
		await expect(palette(page)).toBeVisible();
		await page.keyboard.press("Escape");
		await expect(palette(page)).toBeHidden();
		await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
	});

	test("a refused handoff keeps the form and says why", async ({ page }) => {
		await listAgents(page);
		await mockCreateHandoff(page, () => ({
			problem: {
				type: "about:blank",
				title: "Bad request",
				status: 400,
				code: "invalid_handoff_what",
				hint: "Describe the work.",
			},
		}));
		await openView(page);
		await page.keyboard.type("payments");
		await expect(rows(page)).toHaveText([/Bob's agent/]);
		await page.keyboard.press("Enter");
		await form(page).getByLabel("What should it do?").fill("Do it");
		await form(page).getByRole("button", { name: "Ask" }).click();

		await expect(form(page).getByRole("alert")).toContainText("Couldn't ask this agent");
		await expect(form(page).getByLabel("What should it do?")).toHaveValue("Do it");
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the view and the form read in ${theme}`, async ({ page }) => {
			await listAgents(page);
			await openView(page);
			await page.keyboard.type("tokens");
			await expect(detail(page)).toContainText("Design systems.");
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await page.screenshot({ path: screenshotPath(`449-handoff-agent-${theme}.png`) });
			await page.keyboard.press("Enter");
			await expect(form(page)).toBeVisible();
			await page.screenshot({ path: screenshotPath(`449-handoff-form-${theme}.png`) });
		});
	}
});

test("a phone has the list without the detail pane", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await listAgents(page);
	await openView(page);
	await expect(rows(page)).toHaveCount(2);
	await expect(detail(page)).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("449-handoff-agent-narrow.png") });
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

// --- what the handoff should do is the Markdown editor (ADR-0040, #820) ---------------------------------------------------
// `↵` is a line and `⌘↵` does nothing (as in the textarea before): the Ask button sends. On the rich field and on the textarea
// it draws first.

const what = (page: Page) => form(page).getByRole("textbox", { name: "What should it do?" });

/** The form of a handoff to Bob's agent, open; the requests it sends are collected. */
async function openRequest(page: Page, size = { width: 1440, height: 900 }) {
	await page.setViewportSize(size);
	await listAgents(page);
	const sent = await mockCreateHandoff(page);
	await openView(page);
	await page.keyboard.type("payments");
	await expect(rows(page)).toHaveText([/Bob's agent/]);
	await page.keyboard.press("Enter");
	await expect(form(page)).toBeVisible();
	return sent;
}

test("what the handoff should do: the field has the focus, `↵` is a line, and `⌘↵` sends nothing (the textarea)", async ({
	page,
}) => {
	const sent = await openRequest(page);
	await expect(editorIn(form(page))).toHaveAttribute("data-implementation", "textarea");
	await expect(what(page)).toBeFocused();
	await page.keyboard.type("one");
	await page.keyboard.press("Enter");
	await page.keyboard.type("two");
	await page.keyboard.press(`${mod}+Enter`);
	await expect(what(page)).toHaveValue("one\ntwo");
	expect(sent).toHaveLength(0);
	await form(page).getByRole("button", { name: "Ask" }).click();
	await expect.poll(() => sent.length).toBe(1);
	expect(sent[0]).toMatchObject({ what: "one\ntwo" });
});

test.describe("the request on the rich field", () => {
	test.use({ richEditor: true });

	test("a list, a code block and a link made with the toolbar are asked for as the Markdown they are", async ({
		page,
	}) => {
		const sent = await openRequest(page);
		await expectRich(form(page));
		await expect(what(page)).toBeFocused();
		await writeListCodeAndLink(page, form(page), what(page));
		await page.keyboard.press(`${mod}+Enter`);
		expect(sent).toHaveLength(0);
		await form(page).getByRole("button", { name: "Ask" }).click();

		await expect.poll(() => sent.length).toBe(1);
		expect(sent[0]).toEqual({
			agent: "bob/agent",
			thread_id: "msg_root",
			what: listCodeAndLink,
		});
		await expect(form(page)).toHaveCount(0);
	});

	test("what is typed is asked for as typed; the limit of 2000 holds; a refusal keeps the text", async ({
		page,
	}) => {
		await listAgents(page);
		await mockCreateHandoff(page, () => ({
			problem: {
				type: "about:blank",
				title: "Bad request",
				status: 400,
				code: "invalid_handoff_what",
				hint: "Describe the work.",
			},
		}));
		await openView(page);
		await page.keyboard.type("payments");
		await page.keyboard.press("Enter");
		await expectRich(form(page));

		await expect(form(page).getByRole("button", { name: "Ask" })).toBeDisabled();
		await what(page).click();
		await page.keyboard.insertText("a".repeat(2000));
		await page.keyboard.type("b");
		await expect(what(page)).toHaveText("a".repeat(2000));
		await expect(form(page).getByRole("button", { name: "Ask" })).toBeEnabled();
		await page.keyboard.press(`${mod}+a`);
		await page.keyboard.type("- keep **this**");
		await form(page).getByRole("button", { name: "Ask" }).click();

		await expect(form(page).getByRole("alert")).toContainText("Couldn't ask this agent");
		await expect(what(page).locator("ul > li")).toHaveText("keep this");
		await expect(what(page).locator("strong")).toHaveText("this");
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the rich request field in ${theme}`, async ({ page }) => {
			await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
			await openRequest(page);
			await expectRich(form(page));
			await page.keyboard.type("Add the **retry column**.");
			await page.screenshot({ path: screenshotPath(`820-handoff-rich-${theme}.png`) });
		});
	}

	test("on a phone the toolbar sits below the field with 44px buttons, and Ask is reachable without `↵`", async ({
		page,
	}) => {
		const sent = await openRequest(page, { width: 390, height: 844 });
		await expectRich(form(page));
		await what(page).click();
		await page.keyboard.type("one");
		const toolbar = form(page).getByRole("toolbar", { name: "Formatting" });
		const field = await what(page).boundingBox();
		const bar = await toolbar.boundingBox();
		expect((bar?.y ?? 0) > (field?.y ?? 0)).toBe(true);
		for (const name of ["Bold", "Bulleted list", "New paragraph"]) {
			const box = await toolbar.getByRole("button", { name }).boundingBox();
			expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
		}
		await toolbar.getByRole("button", { name: "New paragraph" }).click();
		await page.keyboard.type("two");
		await page.screenshot({ path: screenshotPath("820-handoff-rich-phone.png") });
		await form(page).getByRole("button", { name: "Ask" }).click();

		await expect.poll(() => sent.length).toBe(1);
		expect(sent[0]).toMatchObject({ what: "one\n\ntwo" });
	});
});
