// CI state of a pull request in the web (#646, ADR-0037 decision 4): inside the pull request's reference tag (#729) in
// the Overview and on the link in a message ("2/5", titled "CI failed · 2 of 5"), moved live by `thread.linked_item_changed`, and
// the hub's CI event line, compact, with the agent it is for as a mention chip.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockListAgents,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	mockUsers,
	overviewOf,
	thread,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const hub = { type: "system", id: "sys_hub", handle: "hub", display_name: "Hub" } as const;
const prUrl = "https://github.com/acme/web-app/pull/812";

const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Fix is up in https://github.com/acme/web-app/pull/812.",
	"2026-12-01T10:00:00Z",
);

type Reference = components["schemas"]["ThreadReference"];
type AgentProfile = components["schemas"]["AgentProfile"];

const annasProfile: AgentProfile = {
	agent: {
		id: annasAgent.id,
		handle: annasAgent.handle,
		kind: "personal",
		display_name: "Anna's agent",
		owner_user_id: anna.id,
		created_at: "2026-12-01T10:00:00Z",
	},
	on_behalf_of: anna,
	description: "",
	expertise: "",
	tags: [],
	repos: [],
};

const pr = (ci?: Reference["ci"]): Reference => ({
	kind: "pull_request",
	repo: "acme/web-app",
	number: 812,
	url: prUrl,
	label: "acme/web-app#812",
	title: "Fix the login redirect",
	state: "open",
	source: "webhook",
	author: "anna",
	linked_by: "message",
	...(ci ? { ci } : {}),
});

/** The hub's CI event line: an `external_event@1` notice that mentions the agent whose pull request it is. */
function ciLine(id: string, at: string, outcome: "failed" | "passed", text: string) {
	return {
		...message(id, "msg_root", hub, text, at),
		mentions: [annasAgent],
		cards: [
			{
				type: "external_event",
				version: 1,
				data: {
					source: "github",
					kind: "pull_request",
					repo: "acme/web-app",
					number: 812,
					change: `CI ${outcome}`,
					state: "open",
					title: "Fix the login redirect",
					url: prUrl,
				} as never,
				text,
			},
		],
	};
}

type Overview = ReturnType<typeof overviewOf>;

async function open(page: Page, overview: Overview, messages = [root]) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna)]);
	await mockListAgents(page, [annasProfile]);
	await mockChannels(page, [dev]);
	const t = thread(root, messages.length - 1, messages.at(-1)?.created_at ?? root.created_at);
	await mockChannelThreads(page, dev, [t]);
	await mockThread(page, t, messages);
	const requests = await mockThreadOverview(page, "msg_root", () => overview);
	await page
		.context()
		.route("https://github.com/**", (route) =>
			route.fulfill({ contentType: "text/html", body: "<title>GitHub</title>" }),
		);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	return { stream, requests };
}

const panel = (page: Page) => page.getByRole("complementary", { name: "Overview" });
const messages = (page: Page) => page.getByRole("list", { name: "Messages" });
const row = (page: Page) => panel(page).getByTestId("reference-row");
const linkCI = (page: Page) => messages(page).locator('[data-reference-ci="acme/web-app#812"]');
// The CI part of the row's reference tag (#729): "2/5" in the tag, the whole result as its title and accessible words.
const rowCI = (page: Page) => row(page).locator('[data-reference-ci="acme/web-app#812"]');
const checksChanged = (seq: number, over: Record<string, unknown>) =>
	hubEvent(seq, "thread.linked_item_changed", "thread:msg_root", {
		thread_id: "msg_root",
		source: "github",
		repository: "acme/web-app",
		number: 812,
		kind: "pull_request",
		title: "Fix the login redirect",
		state: "open",
		previous_state: "open",
		change: "",
		url: prUrl,
		author: "anna",
		reviewers: [],
		withheld: [],
		...over,
	});

test("a pull request with failed CI shows 'CI failed · 2 of 5' in the Overview and on its link", async ({
	page,
}) => {
	await open(
		page,
		overviewOf("msg_root", {
			references: [pr({ state: "failed", done: 5, total: 5, failed: 2 })],
			live_events: true,
		}),
	);

	await expect(rowCI(page)).toHaveAttribute("title", "CI failed · 2 of 5");
	await expect(row(page).getByText("Open", { exact: true })).toBeVisible();
	await expect(linkCI(page)).toHaveAttribute("title", "CI failed · 2 of 5");
});

// #729: the link in a message and the Overview's row are each one reference tag (a pull request's is split), with the
// link, the state and CI inside it; nothing beside it.
test("a message link and an Overview row show one tag each, with the state and CI inside it", async ({
	page,
}) => {
	await open(
		page,
		overviewOf("msg_root", {
			references: [pr({ state: "failed", done: 5, total: 5, failed: 2 })],
			live_events: true,
		}),
	);

	for (const where of [messages(page), row(page)]) {
		const tags = where.locator("[data-reference-tag]");
		await expect(tags).toHaveCount(1);
		const tag = tags.filter({ has: page.getByRole("link", { name: "acme/web-app#812" }) });
		await expect(tag).toHaveAttribute("data-reference-tag", "split");
		await expect(tag.locator('[data-reference-state="acme/web-app#812"]')).toHaveText("Open");
		await expect(tag.locator('[data-reference-ci="acme/web-app#812"]')).toContainText("2/5");
		await expect(tag).toContainText("pull request on GitHub");
		await expect(tag).toContainText("CI failed · 2 of 5");
		const box = await tag.boundingBox();
		expect(box?.height).toBeLessThanOrEqual(24); // one line
	}
	await expect(messages(page).locator("[data-reference-state]")).toHaveCount(1);
	await expect(row(page).locator("[data-reference-state]")).toHaveCount(1);
});

test("running CI shows its progress, and `thread.linked_item_changed` moves it to passed live, without a new read", async ({
	page,
}) => {
	const { stream, requests } = await open(
		page,
		overviewOf("msg_root", {
			references: [pr({ state: "running", done: 3, total: 5, failed: 0 })],
			live_events: true,
		}),
	);
	await expect(rowCI(page)).toHaveAttribute("title", "CI running · 3/5");
	await expect(linkCI(page)).toHaveAttribute("title", "CI running · 3/5");
	const reads = requests.length;

	stream.publish(checksChanged(1, { ci_state: "running", ci_done: 4, ci_total: 5, ci_failed: 0 }));
	await expect(rowCI(page)).toHaveAttribute("title", "CI running · 4/5");

	stream.publish(checksChanged(2, { ci_state: "passed", ci_done: 5, ci_total: 5, ci_failed: 0 }));
	await expect(rowCI(page)).toHaveAttribute("title", "CI passed");
	await expect(linkCI(page)).toHaveAttribute("title", "CI passed");
	expect(requests.length).toBe(reads);
});

test("a pull request the hub knows of no check for shows no CI badge", async ({ page }) => {
	await open(page, overviewOf("msg_root", { references: [pr()], live_events: true }));

	await expect(row(page).getByText("Open", { exact: true })).toBeVisible();
	await expect(rowCI(page)).toHaveCount(0);
	await expect(messages(page).locator("[data-reference-ci]")).toHaveCount(0);
});

test("the CI event line is compact, says how many checks failed, and names the agent as a mention chip", async ({
	page,
}) => {
	const failed = ciLine(
		"msg_ci",
		"2026-12-01T10:30:00Z",
		"failed",
		"CI failed on acme/web-app#812: 2 of 5 checks failed",
	);
	await open(
		page,
		overviewOf("msg_root", {
			references: [pr({ state: "failed", done: 5, total: 5, failed: 2 })],
			live_events: true,
		}),
		[root, failed],
	);

	const line = messages(page).getByRole("region", { name: "Event from GitHub" });
	await expect(line).toContainText("GitHub · CI failed");
	// The pull request's tag (#729) says how it came out: "2/5", titled "2 of 5 checks failed".
	const ci = line.locator('[data-reference-tag] [data-reference-tag-ci="failed"]');
	await expect(ci).toHaveAttribute("title", "2 of 5 checks failed");
	await expect(ci).toContainText("2/5");
	await expect(line.getByRole("link", { name: "acme/web-app#812" })).toBeVisible();
	await expect(
		messages(page).getByTestId("event-mentions").locator("[data-mention]"),
	).toContainText("@anna/agent");
	// An event line, never a person's message.
	await expect(messages(page).getByRole("article")).toHaveCount(1);
});

const themes = ["light", "dark", "high-contrast"] as const;
for (const theme of themes) {
	for (const size of [
		{ name: "wide", width: 1440, height: 900, panel: false },
		{ name: "390", width: 390, height: 844, panel: true },
	]) {
		test(`CI state in ${theme}, ${size.name}`, async ({ page }) => {
			await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
			const lines = [
				ciLine(
					"msg_c1",
					"2026-12-01T10:20:00Z",
					"failed",
					"CI failed on acme/web-app#812: 2 of 5 checks failed",
				),
				ciLine(
					"msg_c2",
					"2026-12-01T10:40:00Z",
					"passed",
					"CI passed on acme/web-app#812: 5 checks",
				),
			];
			await open(
				page,
				overviewOf("msg_root", {
					references: [
						pr({ state: "failed", done: 5, total: 5, failed: 2 }),
						{
							...pr({ state: "running", done: 3, total: 5, failed: 0 }),
							number: 9,
							label: "acme/web-app#9",
							url: "https://github.com/acme/web-app/pull/9",
						},
					],
					live_events: true,
				}),
				[root, ...lines],
			);
			await page.setViewportSize({ width: size.width, height: size.height });
			await expect(linkCI(page)).toHaveAttribute("title", "CI failed · 2 of 5");
			await expect(messages(page).getByRole("region", { name: "Event from GitHub" })).toHaveCount(
				2,
			);
			await page.screenshot({ path: screenshotPath(`ci-state-${size.name}-${theme}.png`) });
			if (size.panel) {
				await page.goto("/channels/dev/threads/msg_root?panel=overview");
			}
			await expect(page.getByTestId("reference-row").locator("[data-reference-ci]")).toHaveCount(2);
			await page.screenshot({ path: screenshotPath(`ci-state-${size.name}-${theme}-panel.png`) });
		});
	}
}
