// Screenshots of the main screens in every theme for docs/screenshots/214-*.png and the PR. Not a test of behaviour, so it
// only runs when asked: `DESIGN_SCREENSHOTS=1 make e2e`.
import { mkdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { expect, type Page, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockWorkStatus,
	thread,
} from "./hub-mocks";

type WorkItem = components["schemas"]["WorkItem"];
type InboxItem = components["schemas"]["InboxItem"];

test.skip(!process.env.DESIGN_SCREENSHOTS, "set DESIGN_SCREENSHOTS=1 to write docs/screenshots");

const out = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..", "docs", "screenshots");
const themes = ["light", "dark", "high-contrast"] as const;

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"## Flaky upload retries\n\nThe retry loop gives up after one `503`. Proposal: honour `Retry-After`, back off exponentially and cap at five tries.\n\n```ts\nconst delay = Math.min(retryAfter ?? 2 ** attempt * 250, 8_000);\nawait sleep(delay);\n```\n\n@anna can you review the migration before I merge?",
	"2026-12-01T10:05:00Z",
	{ harness: "claude-code", label: "#214 tokens and themes" },
);
const reply = message(
	"msg_reply",
	"msg_root",
	bob,
	"Looks good to me. Cap at five tries is fine.",
	"2026-12-01T10:30:00Z",
);
const other = message(
	"msg_other",
	"msg_other",
	bob,
	"Preview deployed (#977).",
	"2026-12-01T09:00:00Z",
);

const base: WorkItem = {
	id: "ses_1",
	kind: "session",
	section: "agent",
	state: "working",
	title: "Flaky upload retries",
	thread_id: "msg_root",
	channel_id: "spc_dev",
	channel_name: "dev",
	repo: "github.com/acme/web-app",
	mode: "work",
	harness: "claude-code",
	since: new Date(Date.now() - 4 * 60_000).toISOString(),
	who: [],
	ask_id: null,
	session_id: "ses_1",
	stoppable: true,
	stop_requested: false,
	status: null,
};
const waitingForMe: WorkItem = {
	...base,
	id: "ask_2",
	kind: "ask",
	section: "waiting_for_me",
	state: "waiting_on_person",
	title: "May I merge the retry column?",
	repo: null,
	mode: null,
	harness: null,
	who: [annasAgent],
	ask_id: "ask_2",
	session_id: null,
	stoppable: false,
};
const inboxItem: InboxItem = {
	id: "inb_1",
	kind: "mention",
	state: "pending",
	recipient: anna,
	message_id: root.id,
	thread_id: root.thread_id,
	channel_id: root.channel_id,
	message: root,
	created_at: root.created_at,
	updated_at: root.created_at,
};

async function shoot(page: Page, theme: (typeof themes)[number], name: string) {
	mkdirSync(out, { recursive: true });
	await page.screenshot({ path: join(out, `214-${name}-${theme}.png`) });
}

for (const theme of themes) {
	test(`main screens in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await page.setViewportSize({ width: 1440, height: 900 });
		await mockSession(page);
		await mockServerInfo(page);
		await mockLiveEventStream(page);
		await mockChannels(page, [dev]);
		await mockChannelThreads(page, dev, [
			thread(root, 1, reply.created_at),
			thread(other, 0, other.created_at),
		]);
		await mockThread(page, thread(root, 1, reply.created_at), [root, reply]);
		await mockWorkStatus(page, () => [base, waitingForMe]);
		await mockInbox(page, [inboxItem]);

		await page.goto("/");
		await expect(page.getByRole("heading", { level: 1, name: "Work in progress" })).toBeVisible();
		await shoot(page, theme, "home");

		await page.goto("/inbox");
		await expect(page.getByRole("heading", { level: 1, name: "Inbox" })).toBeVisible();
		await shoot(page, theme, "inbox");

		await page.goto("/channels/dev/threads/msg_root");
		await expect(page.getByRole("article").first()).toBeVisible();
		await page.evaluate(() => document.fonts.ready);
		await shoot(page, theme, "thread");

		await page.keyboard.press("ControlOrMeta+k");
		await expect(page.getByRole("dialog")).toBeVisible();
		await shoot(page, theme, "command");
	});
}
