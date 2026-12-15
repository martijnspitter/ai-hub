// Send later (#309): a message written now, held until a time you pick. The web part that needs no API: the commands
// run against an in-memory stand-in (the e2e build sets VITE_SCHEDULED_MESSAGES=1), so what is checked here is the
// composer's action and key, the time picker and its limits, the "Scheduled (n)" line, the sidebar row and the list.
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Retry queue: two retries finish together",
	"2026-12-16T09:05:00Z",
);
const rootThread = thread(root, 0, root.created_at);

// The viewer's zone and "now" are fixed, so "Tomorrow at 09:00" and "Today at 11:30" read the same on every machine.
test.use({ timezoneId: "Europe/Amsterdam", locale: "en-US" });

test.beforeEach(async ({ page }) => {
	await page.clock.setFixedTime(new Date("2026-12-16T10:30:00+01:00"));
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [rootThread]);
	await mockThread(page, rootThread, [root]);
});

const composer = (page: Page) => page.getByRole("combobox", { name: "Reply in thread" });
const picker = (page: Page) => page.getByRole("dialog", { name: "Send later" });
const line = (page: Page) => page.getByTestId("scheduled-line");

/** Writes a reply, opens the picker with the button and chooses `choice`; the dialog stays open. */
async function pick(page: Page, text: string, choice: string) {
	await composer(page).fill(text);
	await page.getByRole("button", { name: "Send later" }).click();
	await expect(picker(page)).toBeVisible();
	await picker(page).getByRole("button", { name: choice }).click();
}

test("Send later: pick a time, the reply is held, and the line, the sidebar and the list show it", async ({
	page,
}) => {
	await page.goto("/channels/dev/threads/msg_root");
	await expect(page.getByRole("button", { name: "Send later" })).toBeDisabled();
	await expect(line(page)).toHaveCount(0);

	await pick(page, "Restart the swarm once the limit resets.", "Tomorrow morning");
	await expect(picker(page).getByTestId("schedule-preview")).toHaveText(
		"Goes out Tomorrow at 09:00.",
	);
	await expect(picker(page)).toContainText("Times are in your time zone, Europe/Amsterdam.");
	await picker(page).getByRole("button", { name: "Schedule" }).click();

	// Held, not sent: the dialog closes, the composer is empty, and nothing was posted to the hub.
	await expect(picker(page)).toBeHidden();
	await expect(composer(page)).toHaveValue("");
	await expect(line(page)).toContainText("Scheduled (1)");
	await expect(line(page)).toContainText("Next: Tomorrow at 09:00");
	const nav = page.getByRole("navigation", { name: "Levels" });
	await expect(
		nav.getByRole("link", { name: /Scheduled/ }).getByLabel("Scheduled messages"),
	).toHaveText("1");

	await page.screenshot({ path: screenshotPath("309-scheduled-composer-line.png") });
	await line(page).getByRole("link", { name: "View" }).click();
	await expect(page).toHaveURL(/\/scheduled$/);
	await expect(page.getByRole("heading", { level: 1, name: "Scheduled" })).toBeVisible();
	const rows = page.getByRole("list", { name: "Scheduled" }).getByRole("listitem");
	await expect(rows).toHaveCount(1);
	await expect(rows).toContainText("#dev");
	await expect(rows).toContainText("Retry queue: two retries finish together");
	await expect(rows).toContainText("Restart the swarm once the limit resets.");
	await expect(rows.locator("time")).toContainText("Tomorrow at 09:00 · in 22 h");
	await page.screenshot({ path: screenshotPath("309-scheduled-list.png") });
});

test("⌘⇧↵ opens the picker from the composer, and the picker keeps the 1 minute to 30 days limits", async ({
	page,
}) => {
	await page.goto("/channels/dev/threads/msg_root");
	await composer(page).fill("Check on this tomorrow");
	await composer(page).press("ControlOrMeta+Shift+Enter");
	await expect(picker(page)).toBeVisible();

	// Nothing is chosen yet: pressing Schedule says what to do, and nothing is held.
	await picker(page).getByRole("button", { name: "Schedule" }).click();
	await expect(picker(page).getByRole("alert")).toHaveText("Choose when it should go out.");

	// "At…": a date and a time, in the viewer's zone.
	await picker(page).getByRole("button", { name: "At…" }).click();
	const date = picker(page).getByLabel("Date");
	const time = picker(page).getByLabel("Time");
	await date.fill("2026-12-16");
	await time.fill("10:30");
	await expect(picker(page).getByRole("alert")).toHaveText(
		"Pick a time at least 1 minute from now.",
	);
	await expect(date).toHaveAttribute("aria-invalid", "true");

	await date.fill("2027-02-10");
	await time.fill("09:00");
	await expect(picker(page).getByRole("alert")).toContainText(
		"Pick a time within the next 30 days",
	);

	await date.fill("2026-12-18");
	await time.fill("14:30");
	await expect(picker(page).getByTestId("schedule-preview")).toHaveText(
		"Goes out Fri, Dec 18 at 14:30.",
	);
	await picker(page).getByRole("button", { name: "Schedule" }).click();
	await expect(picker(page)).toBeHidden();
	await expect(line(page)).toContainText("Next: Fri, Dec 18 at 14:30");
});

test("Cancel in the picker keeps the text where it was", async ({ page }) => {
	await page.goto("/channels/dev/threads/msg_root");
	await pick(page, "Not yet", "In 1 hour");
	await expect(picker(page).getByTestId("schedule-preview")).toHaveText("Goes out Today at 11:30.");
	await picker(page).getByRole("button", { name: "Cancel" }).click();
	await expect(picker(page)).toBeHidden();
	await expect(composer(page)).toHaveValue("Not yet");
	await expect(line(page)).toHaveCount(0);
});

test("the Scheduled list: edit, reschedule, send now and cancel", async ({ page }) => {
	await page.goto("/channels/dev/threads/msg_root");
	await pick(page, "First: restart the swarm", "In 3 hours");
	await picker(page).getByRole("button", { name: "Schedule" }).click();
	await expect(line(page)).toContainText("Scheduled (1)");
	await pick(page, "Second: check on the PR", "Tomorrow morning");
	await picker(page).getByRole("button", { name: "Schedule" }).click();
	await expect(line(page)).toContainText("Scheduled (2)");
	await expect(line(page)).toContainText("Next: Today at 13:30");

	await line(page).getByRole("link", { name: "View" }).click();
	const rows = page.getByRole("list", { name: "Scheduled" }).getByRole("listitem");
	await expect(rows).toHaveCount(2);
	// Soonest first.
	await expect(rows.nth(0)).toContainText("First: restart the swarm");
	await expect(rows.nth(1)).toContainText("Second: check on the PR");

	// Edit: the text and the time.
	const first = rows.filter({ hasText: "First: restart" });
	await first.getByRole("button", { name: "Edit" }).click();
	const edit = page.getByRole("dialog", { name: "Edit scheduled message" });
	await expect(edit.getByRole("textbox", { name: "Message" })).toHaveValue(
		"First: restart the swarm",
	);
	await edit
		.getByRole("textbox", { name: "Message" })
		.fill("First: restart the swarm, then the tests");
	await edit.getByLabel("Time").fill("16:45");
	await edit.getByRole("button", { name: "Save" }).click();
	await expect(edit).toBeHidden();
	await expect(rows.filter({ hasText: "then the tests" })).toContainText("Today at 16:45");

	// Reschedule: only the time; the text stays.
	const second = rows.filter({ hasText: "Second: check" });
	await second.getByRole("button", { name: "Reschedule" }).click();
	const move = page.getByRole("dialog", { name: "Reschedule" });
	await expect(move.getByRole("textbox", { name: "Message" })).toHaveCount(0);
	await move.getByRole("button", { name: "In 1 hour" }).click();
	await move.getByRole("button", { name: "Reschedule" }).click();
	await expect(move).toBeHidden();
	await expect(rows.filter({ hasText: "Second: check" })).toContainText("Today at 11:30");
	await expect(rows.nth(0)).toContainText("Second: check on the PR");

	// A time the hub would refuse stays in the dialog, in words.
	await rows
		.filter({ hasText: "Second: check" })
		.getByRole("button", { name: "Reschedule" })
		.click();
	await move.getByRole("button", { name: "At…" }).click();
	await move.getByLabel("Date").fill("2026-12-10");
	await move.getByRole("button", { name: "Reschedule" }).click();
	await expect(move.getByRole("alert")).toHaveText("Pick a time at least 1 minute from now.");
	await move.getByRole("button", { name: "Cancel" }).click();

	// Send now and cancel leave the list.
	await rows.filter({ hasText: "Second: check" }).getByRole("button", { name: "Send now" }).click();
	await expect(rows).toHaveCount(1);
	await rows.getByRole("button", { name: "Cancel" }).click();
	await expect(page.getByText("Nothing scheduled.")).toBeVisible();
	await expect(
		page.getByRole("navigation", { name: "Levels" }).getByRole("link", { name: /Scheduled/ }),
	).toHaveCount(0);
});

test("the keys on the selected message: t reschedules, s sends now", async ({ page }) => {
	await page.goto("/channels/dev/threads/msg_root");
	await pick(page, "Keys", "Tomorrow morning");
	await picker(page).getByRole("button", { name: "Schedule" }).click();
	await line(page).getByRole("link", { name: "View" }).click();
	const rows = page.getByRole("list", { name: "Scheduled" }).getByRole("listitem");
	await expect(rows).toHaveCount(1);
	await rows.getByText("Keys").click();
	await page.keyboard.press("t");
	await expect(page.getByRole("dialog", { name: "Reschedule" })).toBeVisible();
	await page.keyboard.press("Escape");
	await expect(page.getByRole("dialog", { name: "Reschedule" })).toBeHidden();
	await page.keyboard.press("s");
	await expect(page.getByText("Nothing scheduled.")).toBeVisible();
});

test("an empty list says what lands here", async ({ page }) => {
	await page.goto("/scheduled");
	await expect(page.getByText("Nothing scheduled.")).toBeVisible();
	await expect(page.getByText(/choose Send later in its composer/)).toBeVisible();
});
