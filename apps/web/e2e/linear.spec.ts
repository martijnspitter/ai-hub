// Linear in the thread (#643, ADR-0037, #425): the Overview lists a Linear issue with its status, assignee and priority;
// a key in a message links in a reference tag with its status (#729) when the hub knows the issue; status changes and
// comments are event lines; "Link a Linear issue" (the header, ⌘K), "Unlink" and "Start a thread from a Linear issue" are
// actions; everything is live through `thread.linked_item_changed` and `thread.issue_unlinked`. With no connection a key
// stays plain text.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	bootstrapExample,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	overviewOf,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const hub = { type: "system", id: "sys_hub", handle: "hub", display_name: "Hub" } as const;
const issueUrl = "https://linear.app/acme/issue/ENG-1234/fix-the-login-redirect";

const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Picking up ENG-1234 now, and ENG-77 too.",
	"2026-12-01T10:00:00Z",
);

type Reference = components["schemas"]["ThreadReference"];

/** A Linear issue as the hub says it for a thread linked to it. */
const issue = (over: Partial<Reference> = {}): Reference => ({
	kind: "issue",
	repo: "ENG",
	number: 1234,
	url: issueUrl,
	label: "ENG-1234",
	title: "Fix the login redirect",
	state: "open",
	source: "webhook",
	provider: "linear",
	status: "In progress",
	assignee: "anna",
	priority: "High",
	linked_by: "link",
	...over,
});

/** The hub's Linear event line (`external_event@1`, source `linear`), as a notice in the thread. */
function linearLine(id: string, at: string, text: string, data: Record<string, unknown>) {
	return {
		...message(id, "msg_root", hub, text, at),
		cards: [
			{
				type: "external_event",
				version: 1,
				data: {
					source: "linear",
					kind: "issue",
					repo: "ENG",
					number: 1234,
					state: "open",
					title: "Fix the login redirect",
					url: issueUrl,
					...data,
				} as never,
				text,
			},
		],
	};
}

const statusLine = (id: string, at: string, status: string, state = "open") =>
	linearLine(id, at, `Linear · issue ENG-1234 → ${status}`, { change: status, status, state });

type Overview = ReturnType<typeof overviewOf>;

async function open(
	page: Page,
	overview: Overview,
	messages = [root],
	path = "/channels/dev/threads/msg_root",
	connected = ["linear"],
) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page, { ...bootstrapExample, connected_services: connected });
	await mockChannels(page, [dev]);
	const last = messages.at(-1)?.created_at ?? root.created_at;
	const t = thread(root, messages.length - 1, last);
	await mockChannelThreads(page, dev, [t]);
	await mockThread(page, t, messages);
	const reads = await mockThreadOverview(page, "msg_root", () => overview);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto(path);
	return { stream, reads };
}

/** Answers the link and unlink calls and records what they were sent. */
async function mockLinearCalls(page: Page) {
	const calls: string[] = [];
	await page.route(
		(url) => url.pathname.startsWith("/v1/threads/msg_root/linear-issues"),
		(route) => {
			const request = route.request();
			const key = decodeURIComponent(request.url().split("/").pop() ?? "");
			const issueKey =
				request.method() === "POST" ? (request.postDataJSON() as { issue: string }).issue : key;
			calls.push(`${request.method()} ${issueKey}`);
			return route.fulfill({
				json: { thread_id: "msg_root", issue: issueKey, linked: request.method() === "POST" },
			});
		},
	);
	return calls;
}

const panel = (page: Page) => page.getByRole("complementary", { name: "Overview" });
const messages = (page: Page) => page.getByRole("list", { name: "Messages" });
const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });

const linked = (seq: number, over: Record<string, unknown> = {}) =>
	hubEvent(seq, "thread.linked_item_changed", "thread:msg_root", {
		thread_id: "msg_root",
		source: "linear",
		repository: "ENG",
		number: 1234,
		kind: "issue",
		title: "Fix the login redirect",
		state: "open",
		previous_state: "In progress",
		change: "",
		url: issueUrl,
		author: "",
		reviewers: [],
		withheld: [],
		status: "In progress",
		assignee: "anna",
		priority: "High",
		...over,
	});

async function openPalette(page: Page) {
	await page.keyboard.press("Control+k");
	await expect(
		palette(page).getByRole("combobox", { name: "Search actions and places" }),
	).toBeFocused();
}

test("the Overview lists a Linear issue with its status, assignee, priority and title", async ({
	page,
}) => {
	await open(page, overviewOf("msg_root", { references: [issue()], live_events: true }));

	const row = panel(page).getByTestId("reference-row");
	await expect(row).toHaveCount(1);
	await expect(row.getByRole("link", { name: "ENG-1234" })).toHaveAttribute("href", issueUrl);
	await expect(row.getByText("In progress", { exact: true })).toBeVisible();
	// The title is in the tag (#835), whole in its name, and not written beside it again.
	await expect(row.locator("[data-reference-title]")).toHaveText("Fix the login redirect");
	await expect(
		row.getByRole("link", { name: "ENG-1234 Fix the login redirect, issue on Linear" }),
	).toHaveAttribute("href", issueUrl);
	await expect(row).toContainText("Linear issue");
	await expect(row.getByText("Fix the login redirect", { exact: true })).toHaveCount(1);
	await expect(row).toContainText("Assigned to anna · High priority");
	await expect(row).toContainText("Linked by hand");
});

test("a key in a message links to the issue with its status pill when the hub knows it", async ({
	page,
}) => {
	await open(page, overviewOf("msg_root", { references: [issue()], live_events: true }));

	const body = messages(page).getByRole("article");
	await expect(body.getByRole("link", { name: "ENG-1234" })).toHaveAttribute("href", issueUrl);
	await expect(body.locator('[data-reference-state="linear:ENG-1234"]')).toHaveText("In progress");
	// ENG-77 is not one the hub knows: plain text.
	await expect(body.getByRole("link", { name: "ENG-77" })).toHaveCount(0);
	await expect(body).toContainText("ENG-77");
});

test("with no connection a key stays plain text, and nothing else is drawn", async ({ page }) => {
	await open(page, overviewOf("msg_root"));

	const body = messages(page).getByRole("article");
	await expect(body).toContainText("Picking up ENG-1234 now");
	await expect(body.locator("a[data-reference]")).toHaveCount(0);
	await expect(body.locator("[data-reference-state]")).toHaveCount(0);
});

test("linking from ⌘K: a pasted key or URL is one row, `↵` links it and the Overview gets it live", async ({
	page,
}) => {
	const { stream, reads } = await open(page, overviewOf("msg_root", { live_events: true }));
	const calls = await mockLinearCalls(page);
	await expect(panel(page).getByTestId("reference-row")).toHaveCount(0);

	await openPalette(page);
	await page.keyboard.type("link a linear");
	await page.keyboard.press("Enter");
	const search = palette(page).getByRole("combobox");
	await expect(search).toHaveAttribute("placeholder", "Paste a Linear issue key or URL…");
	await expect(palette(page).getByText("Paste a Linear issue")).toBeVisible();
	await page.keyboard.type("not an issue");
	await expect(palette(page).getByText("That isn't a Linear issue key or URL")).toBeVisible();
	await search.fill(issueUrl);
	await expect(palette(page).getByRole("option")).toHaveText([/Link ENG-1234 to this thread/]);
	await page.screenshot({ path: screenshotPath("linear-link-command-centre.png") });
	const before = reads.length;
	await page.keyboard.press("Enter");

	await expect.poll(() => calls).toEqual(["POST ENG-1234"]);
	await expect(palette(page)).toBeHidden();
	stream.publish(linked(1, { previous_state: "" }));
	const row = panel(page).getByTestId("reference-row");
	await expect(row).toHaveCount(1);
	await expect(row).toContainText("ENG-1234");
	await expect(row.getByText("In progress", { exact: true })).toBeVisible();
	await expect(messages(page).locator('[data-reference-state="linear:ENG-1234"]')).toHaveText(
		"In progress",
	);
	// Live: no new read of the Overview.
	expect(reads.length).toBe(before);
});

test("with no Linear connection nothing of it is offered: no header button, no ⌘K entries, no Unlink", async ({
	page,
}) => {
	await open(
		page,
		overviewOf("msg_root", { references: [issue()], live_events: true }),
		[root],
		"/channels/dev/threads/msg_root",
		["github"],
	);

	await expect(panel(page).getByTestId("reference-row")).toHaveCount(1);
	await expect(page.getByRole("button", { name: "Link a Linear issue" })).toHaveCount(0);
	await expect(panel(page).getByRole("button", { name: /Unlink/ })).toHaveCount(0);
	await openPalette(page);
	await page.keyboard.type("linear");
	await expect(palette(page).getByRole("option", { name: /Linear issue/ })).toHaveCount(0);
});

test("with no Linear connection a channel has no ⌘K entry to start a thread from an issue", async ({
	page,
}) => {
	await open(page, overviewOf("msg_root"), [root], "/channels/dev", []);

	await expect(
		page.getByRole("navigation", { name: "Conversations" }).getByRole("link", { name: "#dev" }),
	).toBeVisible();
	await openPalette(page);
	await page.keyboard.type("linear");
	await expect(palette(page).getByRole("option", { name: /Linear issue/ })).toHaveCount(0);
});

test("with a Linear connection both are offered, and a connection made or revoked shows live", async ({
	page,
}) => {
	const { stream } = await open(
		page,
		overviewOf("msg_root", { live_events: true }),
		[root],
		"/channels/dev/threads/msg_root",
		[],
	);
	const button = page.getByRole("button", { name: "Link a Linear issue" });
	await expect(messages(page).getByRole("article")).toContainText("Picking up ENG-1234");
	await expect(button).toHaveCount(0);

	stream.publish(
		hubEvent(1, "connection.created", "connection:con_1", {
			connection_id: "con_1",
			kind: "linear",
			app_id: 0,
			installation_id: 0,
			workspace: "acme",
			teams: ["ENG"],
		}),
	);
	await expect(button).toBeVisible();
	await openPalette(page);
	await page.keyboard.type("link a linear");
	await expect(palette(page).getByRole("option", { name: /Link a Linear issue/ })).toBeVisible();
	await page.keyboard.press("Escape");

	stream.publish(
		hubEvent(2, "connection.revoked", "connection:con_1", {
			connection_id: "con_1",
			kind: "linear",
		}),
	);
	await expect(button).toHaveCount(0);
});

test("the thread's header has the same action: a button that opens the command centre in the link view", async ({
	page,
}) => {
	await open(page, overviewOf("msg_root", { live_events: true }));

	await page.getByRole("button", { name: "Link a Linear issue" }).click();
	await expect(palette(page).getByRole("combobox")).toHaveAttribute(
		"placeholder",
		"Paste a Linear issue key or URL…",
	);
});

test("a view that reads the thread on screen is not resumed: closed, then ⌘K from another place is the root (#648)", async ({
	page,
}) => {
	await open(page, overviewOf("msg_root", { live_events: true }));
	await page.getByRole("button", { name: "Link a Linear issue" }).click();
	await expect(palette(page).getByRole("combobox")).toHaveAttribute(
		"placeholder",
		"Paste a Linear issue key or URL…",
	);

	// Click outside: it closes and would remember, but this view is bound to the thread it was opened in.
	await page.mouse.click(5, 5);
	await expect(palette(page)).toBeHidden();
	await page
		.getByRole("navigation", { name: "Conversations" })
		.getByRole("link", { name: "#dev" })
		.click();
	await openPalette(page);
	await expect(palette(page).getByRole("combobox")).not.toHaveAttribute(
		"placeholder",
		"Paste a Linear issue key or URL…",
	);
});

test("Unlink removes the issue from the Overview, and its pill from the message, live", async ({
	page,
}) => {
	const { stream } = await open(
		page,
		overviewOf("msg_root", { references: [issue()], live_events: true }),
	);
	const calls = await mockLinearCalls(page);
	const row = panel(page).getByTestId("reference-row");
	await expect(row).toHaveCount(1);

	await row.getByRole("button", { name: "Unlink ENG-1234" }).click();

	await expect.poll(() => calls).toEqual(["DELETE ENG-1234"]);
	stream.publish(
		hubEvent(2, "thread.issue_unlinked", "thread:msg_root", {
			thread_id: "msg_root",
			issue: "ENG-1234",
		}),
	);
	await expect(row).toHaveCount(0);
	await expect(messages(page).locator("[data-reference-state]")).toHaveCount(0);
});

test("a status change arrives as a line and moves the pill and the Overview, without a new read", async ({
	page,
}) => {
	const { stream, reads } = await open(
		page,
		overviewOf("msg_root", { references: [issue()], live_events: true }),
	);
	const pill = messages(page).locator('[data-reference-state="linear:ENG-1234"]');
	await expect(pill).toHaveText("In progress");
	const before = reads.length;

	stream.publish(
		linked(3, { state: "closed", previous_state: "In progress", change: "Done", status: "Done" }),
	);

	await expect(pill).toHaveText("Done");
	await expect(
		panel(page).getByTestId("reference-row").getByText("Done", { exact: true }),
	).toBeVisible();
	expect(reads.length).toBe(before);
});

test("a status change is a compact line from Linear, never a person's message", async ({
	page,
}) => {
	await open(
		page,
		overviewOf("msg_root", {
			references: [issue({ status: "Done", state: "closed" })],
			live_events: true,
		}),
		[root, statusLine("msg_evt", "2026-12-01T10:30:00Z", "Done", "closed")],
	);

	const line = messages(page).getByRole("region", { name: "Event from Linear" });
	await expect(line).toContainText("Linear · moved to");
	// The issue is one reference tag (#729): a rail like a GitHub issue's, its status in the team's own word.
	const tag = line.locator("[data-reference-tag]");
	await expect(tag).toHaveAttribute("data-reference-tag", "rail");
	await expect(tag.getByText("Done", { exact: true })).toBeVisible();
	await expect(tag.getByRole("link", { name: "ENG-1234" })).toHaveAttribute("href", issueUrl);
	await expect(tag.locator("[data-reference-title]")).toHaveText("Fix the login redirect");
	// The title is in the tag, not on a line of its own (#835).
	await expect(line.getByText("Fix the login redirect", { exact: true })).toHaveCount(1);
	await expect(messages(page).getByRole("article")).toHaveCount(1);
});

test("a comment line shows its author and text, and folds", async ({ page }) => {
	const comment = linearLine(
		"msg_cmt",
		"2026-12-01T10:40:00Z",
		"Linear · anna commented on ENG-1234",
		{
			change: "commented",
			comment_id: "c1",
			author: "anna",
			body: "Reproduced it on staging.\nThe redirect drops the query string.",
			edited: true,
		},
	);
	await open(page, overviewOf("msg_root", { references: [issue()], live_events: true }), [
		root,
		comment,
	]);

	const line = messages(page).getByRole("region", { name: "Event from Linear" });
	await expect(line).toContainText("Linear · anna commented on ENG-1234");
	await expect(line).toContainText("(edited)");
	await expect(line.getByTestId("event-comment")).toContainText("Reproduced it on staging.");
	await expect(line.getByTestId("event-comment")).toContainText("drops the query string");
	await line.locator("summary").click();
	await expect(line.getByTestId("event-comment")).toBeHidden();
});

test("Start a thread from a Linear issue: a new thread in the channel that links it, opened", async ({
	page,
}) => {
	const { stream: _ } = await open(page, overviewOf("msg_root"), [root], "/channels/dev");
	const calls = await mockLinearCalls(page);
	const fresh = message("msg_new", "msg_new", annasAgent, "ENG-9", "2026-12-02T09:00:00Z");
	const posted = await mockPost(page, `/v1/channels/${dev.id}/messages`, () => fresh);
	await mockThread(page, thread(fresh, 0, fresh.created_at), [fresh]);
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_new/linear-issues",
		(route) => route.fulfill({ json: { thread_id: "msg_new", issue: "ENG-9", linked: true } }),
	);
	await mockThreadOverview(page, "msg_new");

	await expect(
		page.getByRole("navigation", { name: "Conversations" }).getByRole("link", { name: "#dev" }),
	).toBeVisible();
	await openPalette(page);
	await page.keyboard.type("start a thread from a linear");
	await page.keyboard.press("Enter");
	await page.keyboard.type("eng-9");
	await expect(palette(page).getByRole("option")).toHaveText([/Start a thread from ENG-9/]);
	await page.keyboard.press("Enter");

	await expect.poll(() => posted.length).toBe(1);
	expect(posted[0]?.postDataJSON()).toEqual({ body: "ENG-9" });
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_new/);
	expect(calls).toEqual([]);
});

/** A Linear issue the hub knows no title or assignee of. */
const { assignee: _assignee, title: _title, ...unassigned } = issue();
const bareIssue: Reference = {
	...unassigned,
	number: 5,
	label: "ENG-5",
	status: "Todo",
	priority: "No priority",
	linked_by: "message",
	url: "https://linear.app/acme/issue/ENG-5",
};

const themes = ["light", "dark", "high-contrast"] as const;
for (const theme of themes) {
	for (const size of [
		{ name: "wide", width: 1440, height: 900 },
		{ name: "390", width: 390, height: 844 },
	]) {
		test(`Linear in the thread in ${theme}, ${size.name}`, async ({ page }) => {
			await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
			const lines = [
				statusLine("msg_e1", "2026-12-01T10:10:00Z", "In progress"),
				linearLine("msg_e2", "2026-12-01T10:20:00Z", "Linear · anna commented on ENG-1234", {
					change: "commented",
					comment_id: "c1",
					author: "anna",
					body: "Reproduced it on staging.\nThe redirect drops the query string.",
				}),
				statusLine("msg_e3", "2026-12-01T10:30:00Z", "Done", "closed"),
			];
			await open(
				page,
				overviewOf("msg_root", {
					references: [issue({ status: "Done", state: "closed" }), bareIssue],
					live_events: true,
				}),
				[root, ...lines],
			);
			await page.setViewportSize({ width: size.width, height: size.height });
			await expect(messages(page).getByRole("region", { name: "Event from Linear" })).toHaveCount(
				3,
			);
			await page.screenshot({ path: screenshotPath(`linear-${size.name}-${theme}.png`) });
			if (size.name === "390") {
				await page.goto("/channels/dev/threads/msg_root?panel=overview");
			}
			await expect(page.getByTestId("reference-row")).toHaveCount(2);
			await page.screenshot({ path: screenshotPath(`linear-${size.name}-${theme}-panel.png`) });
		});
	}
}
