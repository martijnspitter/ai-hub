// A command's answer as one result card (#752, ADR-0038 amendment 2): the frame where the invocation line was (queued,
// running, failed with Run again), then the agent's message as the card in its command's layout (/review in tabs, /standup
// in columns, stacked on a phone), superseded once it ran again; Copy as Markdown and Reply to a finding. All of it live
// from the event stream.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	hubEvent,
	message,
	messageCardUpdated,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockCommands,
	mockLiveEventStream,
	mockRunCommand,
	mockServerInfo,
	mockSession,
	mockThread,
	starSpaces,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Message = components["schemas"]["Message"];
type ResultCard = components["schemas"]["CommandResultCardV1"];
type Command = components["schemas"]["Command"];

const themes = ["light", "dark", "high-contrast"] as const;

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Starting on the upload retries.",
	"2026-12-15T17:00:00Z",
);

const review: Command = {
	extension_id: "hub",
	extension_name: "Hub",
	source: "hub",
	id: "review",
	kind: "prompt",
	title: "Review a pull request",
	description: "Reads a pull request and says whether it is ready.",
	effects: "read",
	args: [{ id: "pr", title: "Pull request", type: "reference", required: true }],
};

const pr = {
	kind: "pull_request",
	label: "acme/web-app#812",
	url: "https://github.com/acme/web-app/pull/812",
	state: "open",
	title: "Retry failed uploads",
};

const actors = {
	invoker: { id: "usr_anna", handle: "anna", display_name: "Anna" },
	agent: { id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" },
};

const reviewSections: ResultCard["sections"] = [
	{
		id: "overview",
		title: "Overview",
		elements: [
			{
				kind: "text",
				body: "Failed uploads are retried up to three times, waiting longer each time.",
			},
			{
				kind: "facts",
				rows: [
					{ label: "Files", value: "2" },
					{ label: "Tests", value: "none for the retry path" },
				],
			},
		],
	},
	{
		id: "diagrams",
		title: "Diagrams",
		elements: [
			{
				kind: "diagram",
				caption: "After the change",
				source:
					"sequenceDiagram\n  Q->>S: upload\n  S-->>Q: network error\n  Q->>S: retry (up to 3)",
			},
		],
	},
	{
		id: "changes",
		title: "Changes",
		elements: [
			{
				kind: "diff",
				path: "apps/web/src/upload/queue.ts",
				hunks: [
					"@@ -40,3 +40,5 @@ export class UploadQueue {\n-    if (!result.ok) {\n+    const attempts = this.attempts.get(upload.id) ?? 0;\n+    if (!result.ok && attempts < maxAttempts) {\n+      return this.retry(upload);\n     }",
				],
			},
		],
	},
	{
		id: "findings",
		title: "Findings",
		elements: [
			{
				kind: "finding",
				severity: "high",
				path: "apps/web/src/upload/queue.ts",
				line: 41,
				title: "The retry count never resets",
				note: "A finished upload keeps its attempts, so a later retry of the same id gives up too early.",
			},
		],
	},
];

function reviewCard(invocationId: string, state: "running" | "done" | "failed"): ResultCard {
	return {
		frame: {
			invocation_id: invocationId,
			extension_id: "hub",
			extension_version: "0.4.0",
			command_id: "review",
			command_title: "Review a pull request",
			...actors,
			args: { pr: "acme/web-app#812" },
			references: [pr],
			state,
			layout: "tabs",
			answered_at: "2026-12-15T17:20:00Z",
		},
		headline: "Retries uploads with backoff; the retry count never resets.",
		outcome: "ready after small fixes",
		sections: reviewSections,
	};
}

const standupCard: ResultCard = {
	frame: {
		invocation_id: "cmi_01s",
		extension_id: "hub",
		extension_version: "0.4.0",
		command_id: "standup",
		command_title: "Write my standup",
		...actors,
		state: "done",
		layout: "columns",
		answered_at: "2026-12-15T09:05:00Z",
	},
	headline: "Two pull requests merged; the upload retries are next.",
	sections: [
		{
			id: "yesterday",
			title: "Yesterday",
			elements: [
				{
					kind: "list",
					rows: [
						{ text: "Login redirect fixed", reference: "acme/web-app#812", state: "merged" },
						{
							text: "Reconnect loop in the event stream",
							reference: "acme/web-app#815",
							state: "merged",
						},
					],
				},
			],
		},
		{
			id: "today",
			title: "Today",
			elements: [
				{
					kind: "list",
					rows: [{ text: "Retry failed uploads", reference: "acme/web-app#821", state: "open" }],
				},
			],
		},
		{
			id: "needs-you",
			title: "Needs you",
			elements: [
				{
					kind: "list",
					rows: [{ text: "Approve the release of v0.4.0", state: "an ask, since 09:12" }],
				},
			],
		},
	],
};

function resultMessage(id: string, card: ResultCard, version = 1): Message {
	return {
		...message(id, "msg_root", annasAgent, card.headline, "2026-12-15T17:20:00Z"),
		cards: [{ type: "command_result", version: 1, data: card, text: card.headline }],
		version,
	};
}

const output = {
	layout: "tabs" as const,
	outcomes: ["ready", "ready after small fixes", "needs another round"],
	sections: [
		{
			id: "overview",
			title: "Overview",
			elements: ["text" as const, "facts" as const],
			required: true,
		},
		{ id: "diagrams", title: "Diagrams", elements: ["diagram" as const], required: true },
		{
			id: "changes",
			title: "Changes",
			elements: ["diff" as const, "code" as const],
			required: true,
		},
		{ id: "findings", title: "Findings", elements: ["finding" as const], required: false },
	],
};

const invoked = (seq: number, invocationId: string) =>
	hubEvent(seq, "command.invoked", "thread:msg_root", {
		invocation_id: invocationId,
		user_id: "usr_anna",
		extension_id: "hub",
		command_id: "review",
		source: "hub",
		kind: "prompt",
		effects: "read",
		agent_id: "agt_anna",
		invoker_id: "usr_anna",
		thread_id: "msg_root",
		args: { pr: "acme/web-app#812" },
		references: { pr: { ...pr, repo: "acme/web-app", number: 812, in_thread: true } },
		output,
	});

const started = (seq: number, invocationId: string) =>
	hubEvent(seq, "command.started", "thread:msg_root", {
		invocation_id: invocationId,
		agent_id: "agt_anna",
		thread_id: "msg_root",
	});

const finished = (seq: number, invocationId: string, state: "done" | "failed", reason?: string) =>
	hubEvent(seq, "command.finished", "thread:msg_root", {
		invocation_id: invocationId,
		agent_id: "agt_anna",
		state,
		thread_id: "msg_root",
		...(reason ? { reason } : {}),
	});

const resultPosted = (seq: number, invocationId: string, messageId: string) =>
	hubEvent(seq, "command.result_posted", "thread:msg_root", {
		invocation_id: invocationId,
		agent_id: "agt_anna",
		thread_id: "msg_root",
		message_id: messageId,
		outcome: "ready after small fixes",
	});

async function setup(page: Page, history: readonly Message[] = []) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await starSpaces(page, dev.id);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, history.length, root.created_at)]);
	await mockThread(page, thread(root, history.length, root.created_at), [root, ...history]);
	await mockCommands(page, [review]);
	return stream;
}

const threadPanel = (page: Page) => page.getByRole("region", { name: "Thread" });
const runs = (page: Page) => page.getByRole("list", { name: "Commands running in this thread" });
const card = (page: Page, command: string) =>
	threadPanel(page)
		.getByRole("list", { name: "Messages" })
		.getByRole("article", { name: `Result of ${command}` });

async function openThread(page: Page) {
	await page.goto("/channels/dev/threads/msg_root");
	await expect(page.getByRole("combobox", { name: "Reply in thread" })).toBeVisible();
}

test("a /review run: the frame queued and running with its sections, then the agent's message is the card in tabs", async ({
	page,
}) => {
	const stream = await setup(page);
	await openThread(page);

	stream.publish(invoked(1, "cmi_01a"));
	const frame = runs(page).getByRole("article", { name: "Result of /review" });
	await expect(frame).toHaveAttribute("data-command-result", "queued");
	await expect(frame).toContainText("Review a pull request");
	await expect(frame).toContainText("For your agent");
	await expect(frame.getByRole("link", { name: /acme\/web-app#812/ })).toBeVisible();
	await expect(frame.getByRole("list", { name: "Sections of the result" })).toContainText(
		"OverviewDiagramsChangesFindings",
	);
	stream.publish(started(2, "cmi_01a"));
	await expect(frame).toHaveAttribute("data-command-result", "running");
	await page.screenshot({ path: screenshotPath("752-result-running.png") });

	// The agent posts its result: that message is the card, and the frame under the thread goes.
	const posted = resultMessage("msg_result", reviewCard("cmi_01a", "running"));
	stream.publish(messagePosted(3, posted), resultPosted(4, "cmi_01a", "msg_result"));
	await expect(runs(page)).toBeHidden();
	const result = card(page, "/review");
	await expect(result).toHaveAttribute("data-command-result", "running");
	await expect(result).toContainText("Retries uploads with backoff; the retry count never resets.");
	await expect(result).toContainText("ready after small fixes");
	await expect(result).toContainText("hub 0.4.0");
	await expect(result).toContainText("Asked by Anna · Anna's agent is answering");
	// The headline is the card's: the message shows it once.
	await expect(
		threadPanel(page).getByText("Retries uploads with backoff; the retry count never resets."),
	).toHaveCount(1);

	// The run ends: the hub updates the card in place.
	stream.publish(
		finished(5, "cmi_01a", "done"),
		messageCardUpdated(
			6,
			resultMessage("msg_result", reviewCard("cmi_01a", "done"), 2),
			annasAgent,
			"2026-12-15T17:21:00Z",
		),
	);
	await expect(result).toHaveAttribute("data-command-result", "done");
	await expect(result).toContainText("Anna's agent answered");

	const tabs = result.getByRole("tablist", { name: "Sections of the result" });
	await expect(tabs.getByRole("tab")).toHaveText(["Overview", "Diagrams", "Changes", "Findings 1"]);
	await expect(result.getByText("Failed uploads are retried up to three times")).toBeVisible();
	await tabs.getByRole("tab", { name: "Changes" }).click();
	const diff = result.getByRole("figure", { name: "Changes in apps/web/src/upload/queue.ts" });
	await expect(diff).toContainText("+3 −1");
	// The finding sits under its line in the diff.
	await expect(diff.getByRole("row", { name: "Finding on line 41" })).toContainText(
		"The retry count never resets",
	);
	await page.screenshot({ path: screenshotPath("752-result-review-tabs.png") });
});

test("/standup draws in columns: Yesterday, Today, Needs you, each row with its reference tag", async ({
	page,
}) => {
	await setup(page, [resultMessage("msg_standup", standupCard)]);
	await openThread(page);
	const result = card(page, "/standup");
	await expect(result).toHaveAttribute("data-command-result", "done");
	for (const [title, text] of [
		["Yesterday", "Login redirect fixed"],
		["Today", "Retry failed uploads"],
		["Needs you", "Approve the release of v0.4.0"],
	] as const) {
		await expect(result.getByRole("region", { name: title })).toContainText(text);
	}
	await expect(
		result
			.getByRole("region", { name: "Yesterday" })
			.getByRole("link", { name: /acme\/web-app#815/ }),
	).toBeVisible();
	await expect(result.getByRole("region", { name: "Needs you" })).toContainText(
		"an ask, since 09:12",
	);
});

test("failed: the frame shows the reason and Run again, which runs it with the same arguments", async ({
	page,
}) => {
	const stream = await setup(page);
	const asked = await mockRunCommand(page);
	await openThread(page);

	stream.publish(
		invoked(1, "cmi_01a"),
		finished(2, "cmi_01a", "failed", "gh isn't installed on Anna's runner"),
	);
	const frame = runs(page).getByRole("article", { name: "Result of /review" });
	await expect(frame).toHaveAttribute("data-command-result", "failed");
	await expect(frame).toContainText("gh isn't installed on Anna's runner");
	await expect(frame.getByRole("list", { name: "Sections of the result" })).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("752-result-failed.png") });

	await frame.getByRole("button", { name: "Run again" }).click();
	await expect
		.poll(() => asked)
		.toEqual([
			{
				extension: "hub",
				command: "review",
				body: { thread: "msg_root", args: { pr: "acme/web-app#812" } },
			},
		]);
	// The new run takes the failed one's place.
	stream.publish(invoked(3, "cmi_01b"));
	await expect(runs(page).getByRole("article")).toHaveCount(1);
	await expect(frame).toHaveAttribute("data-command-result", "queued");
});

test("Run again on a card marks it superseded once the new run arrives", async ({ page }) => {
	const stream = await setup(page, [resultMessage("msg_result", reviewCard("cmi_01a", "done"))]);
	const asked = await mockRunCommand(page);
	await openThread(page);

	const result = card(page, "/review");
	await expect(result).toHaveAttribute("data-command-result", "done");
	await result.getByRole("button", { name: "Run again" }).click();
	await expect.poll(() => asked.length).toBe(1);
	expect(asked[0]?.body).toEqual({ thread: "msg_root", args: { pr: "acme/web-app#812" } });

	stream.publish(invoked(1, "cmi_01b"));
	await expect(result).toHaveAttribute("data-command-result", "superseded");
	await expect(result.getByText("Superseded", { exact: true })).toBeVisible();
	await expect(result.getByRole("button", { name: "Run again" })).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("752-result-superseded.png") });
});

test("Copy as Markdown copies the card's text; Reply quotes a finding in the composer", async ({
	page,
}) => {
	await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
	await setup(page, [resultMessage("msg_result", reviewCard("cmi_01a", "done"))]);
	await openThread(page);
	const result = card(page, "/review");

	await result.getByRole("button", { name: "Copy as Markdown" }).click();
	await expect(result.getByRole("button", { name: "Copied" })).toBeVisible();
	const copied = await page.evaluate(() => navigator.clipboard.readText());
	expect(copied).toContain("**/review** · Review a pull request · Done · ready after small fixes");
	expect(copied).toContain("## Findings");

	await result.getByRole("tab", { name: "Findings 1" }).click();
	await result
		.getByRole("button", { name: "Reply to the finding at apps/web/src/upload/queue.ts:41" })
		.click();
	const composer = page.getByRole("combobox", { name: "Reply in thread" });
	await expect(composer).toBeFocused();
	await expect(composer).toHaveValue(
		"> **High · `apps/web/src/upload/queue.ts:41`** The retry count never resets\n>\n> A finished upload keeps its attempts, so a later retry of the same id gives up too early.\n\n",
	);
});

test("on a phone the sections stack instead of tabs", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await setup(page, [resultMessage("msg_result", reviewCard("cmi_01a", "done"))]);
	await page.goto("/channels/dev/threads/msg_root");
	const result = page.getByRole("article", { name: "Result of /review" });
	await expect(result).toBeVisible();
	await expect(result.getByRole("tablist")).toHaveCount(0);
	for (const title of ["Overview", "Diagrams", "Changes", "Findings"]) {
		await expect(result.getByRole("region", { name: title })).toBeVisible();
	}
	await page.screenshot({ path: screenshotPath("752-result-phone.png"), fullPage: true });
});

for (const theme of themes) {
	test(`the result card in ${theme}: /review in tabs, /standup in columns, a run queued`, async ({
		page,
	}) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		const stream = await setup(page, [
			resultMessage("msg_standup", standupCard),
			resultMessage("msg_result", reviewCard("cmi_01a", "done")),
		]);
		await openThread(page);
		stream.publish(invoked(1, "cmi_01c"));
		await expect(runs(page).getByRole("article", { name: "Result of /review" })).toHaveAttribute(
			"data-command-result",
			"queued",
		);
		await expect(card(page, "/standup")).toBeVisible();
		await page.screenshot({ path: screenshotPath(`752-result-cards-${theme}.png`) });
		await card(page, "/review").screenshot({
			path: screenshotPath(`752-result-review-${theme}.png`),
		});
		await card(page, "/standup").screenshot({
			path: screenshotPath(`752-result-standup-${theme}.png`),
		});
	});
}
