// Crossing the narrow/wide breakpoint (768px) keeps the page: one tree, so drafts, forms, the command centre's query and
// the reads they hold survive a resize, a rotation or opening devtools (#520).
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockCreateHandoff,
	mockEventStream,
	mockListAgents,
	mockLiveEventStream,
	mockSearch,
	mockServerInfo,
	mockSession,
	mockSetMe,
	mockThread,
	mockThreadOverview,
	overviewOf,
	thread,
} from "./hub-mocks";
import { quietPeriod, renderSettled } from "./settle";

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

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { participants: [annasAgent, bob] }),
	);
});

/** Counts the `/v1` requests made while `during` runs (a settle time included). */
// The sidebar's lists and what only one layout shows (the wide thread panel, the session line) read when they mount, so they
// read again each time their layout comes back. Everything else is the page, which must not mount again.
const layoutOwned =
	/\/v1\/(inbox|channels|me\/onboarding|work|swarms|thread-sessions|runners|threads\/msg_root\/overview)$/;
const marks: string[] = [];
async function countReads(page: Page, during: () => Promise<void>) {
	const seen = marks;
	seen.length = 0;
	const onRequest = (request: { method(): string; url(): string }) => {
		if (new URL(request.url()).pathname.startsWith("/v1/")) {
			seen.push(`${request.method()} ${new URL(request.url()).pathname}`);
		}
	};
	page.on("request", onRequest);
	await during();
	await quietPeriod(page);
	page.off("request", onRequest);
	return seen.filter((read) => !layoutOwned.test(read));
}

async function cross(page: Page) {
	await page.setViewportSize({ width: 390, height: 844 });
	await renderSettled(page);
	await page.setViewportSize({ width: 1280, height: 800 });
	await renderSettled(page);
}

test("a composer draft survives 1280 → 390 → 1280, and the resize reads nothing again", async ({
	page,
}) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto("/channels/dev/threads/msg_root");
	const composer = page.getByRole("combobox").first();
	await composer.fill("a half-written reply");
	await expect(page.getByRole("region", { name: "Thread" })).toBeVisible();
	await renderSettled(page);

	const reads = await countReads(page, () => cross(page));
	await expect(page.getByRole("combobox").first()).toHaveValue("a half-written reply");
	expect(reads).toEqual([]);
});

test("a handoff form draft survives the breakpoint", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockListAgents(page, [
		{
			agent: {
				id: bobsAgent.id,
				kind: "personal",
				handle: bobsAgent.handle,
				display_name: bobsAgent.display_name,
				owner_user_id: bob.id,
				created_at: "2026-12-01T10:00:00Z",
			},
			on_behalf_of: bob,
			description: "Backend.",
			expertise: "Payments",
			tags: [],
			repos: [],
		},
	]);
	await mockCreateHandoff(page);
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto("/channels/dev/threads/msg_root");
	const panel = page.getByRole("region", { name: "Thread" });
	await panel.getByRole("button", { name: "Hand off" }).click();
	await expect(page.getByRole("option", { name: /Bob's agent/ })).toBeVisible();
	await page.keyboard.press("Enter");
	const form = () => page.getByRole("dialog", { name: "Hand off work" });
	await form().getByLabel("What should it do?").fill("Add the retry column.");
	await form().getByLabel("Repo (optional)").fill("github.com/acme/api");

	await cross(page);
	await expect(form().getByLabel("What should it do?")).toHaveValue("Add the retry column.");
	await expect(form().getByLabel("Repo (optional)")).toHaveValue("github.com/acme/api");
});

test("a settings form draft (your name) survives the breakpoint", async ({ page }) => {
	await mockSetMe(page);
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto("/settings/profile");
	const name = page.getByLabel(/^Name|Display name/).first();
	await name.fill("Anna B.");
	await renderSettled(page);

	const reads = await countReads(page, () => cross(page));
	await expect(page.getByLabel(/^Name|Display name/).first()).toHaveValue("Anna B.");
	expect(reads).toEqual([]);
});

test("a command-centre query survives the breakpoint, and reads nothing again", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [] }));
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto("/channels/dev");
	await expect(page.getByRole("link", { name: "#dev" }).first()).toBeVisible();
	await page.keyboard.press("Control+k");
	const box = page.getByRole("combobox", { name: "Search actions, places and messages" });
	const searched = page.waitForRequest(
		(request) => new URL(request.url()).pathname === "/v1/search",
	);
	await box.fill("inbox");
	await searched; // the debounced search is out before we count what a resize reads
	await renderSettled(page);

	const reads = await countReads(page, () => cross(page));
	await expect(
		page.getByRole("combobox", { name: "Search actions, places and messages" }),
	).toHaveValue("inbox");
	expect(reads).toEqual([]);
});
