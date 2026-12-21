// Send later (#309): a message written now, held by the hub until a time you pick. The hub's side is a small stand-in
// (e2e/scheduled-mocks.ts): a post with `send_at` answers 202, and what the hub then publishes on your own stream
// (`message.scheduled`, `…schedule_edited`, `…schedule_cancelled`, `…schedule_failed`, and the `message.posted` that
// carries `scheduled_id`) is all that changes the list. Checked here: the composer's action and key, the time picker and its
// limits, the "Scheduled (n)" line, the sidebar row, the list (edit, reschedule, send now, cancel with its question),
// what is said when the hub refuses, a message the hub could not post, and one posted at its time.
import { expect, type Page, type Request, test } from "./fixtures";
import {
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import {
	editorIn,
	expectRich,
	listCodeAndLink,
	mod,
	toEnd,
	writeListCodeAndLink,
} from "./markdown-field";
import { mockScheduledHub, scheduledFixture } from "./scheduled-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

const dev = channel("dev");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Retry queue: two retries finish together",
	"2026-12-16T09:05:00Z",
);
const rootThread = thread(root, 0, root.created_at);

// The viewer's zone and "now" are fixed, so "Tomorrow at 09:00" and "Today at 13:30" read the same on every machine. The
// clock is installed (it ticks on, and `fastForward` moves it) so a message can come due.
test.use({ timezoneId: "Europe/Amsterdam", locale: "en-US" });

test.beforeEach(async ({ page }) => {
	await page.clock.install({ time: new Date("2026-12-16T10:30:00+01:00") });
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [rootThread]);
	await mockThread(page, rootThread, [root]);
});

/** The hub's stand-in, with its stream; `initial` are already held when the page loads. */
async function hubWith(page: Page, ...initial: ReturnType<typeof scheduledFixture>[]) {
	const live = await mockLiveEventStream(page);
	return mockScheduledHub(page, live, initial);
}

const composer = (page: Page) => page.getByRole("combobox", { name: "Reply in thread" });
const sendOptions = (page: Page) => page.getByRole("button", { name: "More send options" });
const sendLaterItem = (page: Page) => page.getByRole("menuitem", { name: /^Send later…/ });
const picker = (page: Page) => page.getByRole("dialog", { name: "Send later" });
const line = (page: Page) => page.getByTestId("scheduled-line");
const rowsOf = (page: Page) => page.getByRole("list", { name: "Scheduled" }).getByRole("listitem");
const asking = (page: Page) => page.getByRole("dialog", { name: "Cancel this scheduled message?" });

/** Writes a reply, opens the picker from the Send button's menu and chooses `choice`; the dialog stays open. */
async function pick(page: Page, text: string, choice: string) {
	await composer(page).fill(text);
	await sendOptions(page).click();
	await sendLaterItem(page).click();
	await expect(picker(page)).toBeVisible();
	await picker(page).getByRole("button", { name: choice }).click();
}

test("Send later: pick a time, edit it under Scheduled, and the hub posts it at its time", async ({
	page,
}) => {
	const hub = await hubWith(page);
	await page.goto("/channels/dev/threads/msg_root");
	// Nothing to send: Send and its chevron are disabled together, and there is no second button beside them.
	await expect(page.getByRole("button", { name: "Send", exact: true })).toBeDisabled();
	await expect(sendOptions(page)).toBeDisabled();
	await expect(page.getByRole("button", { name: "Send later" })).toHaveCount(0);
	await expect(line(page)).toHaveCount(0);

	await pick(page, "Restart the swarm once the limit resets.", "In 3 hours");
	await expect(picker(page).getByTestId("schedule-preview")).toHaveText("Goes out Today at 13:30.");
	await expect(picker(page)).toContainText("Times are in your time zone, Europe/Amsterdam.");
	await picker(page).getByRole("button", { name: "Schedule" }).click();

	// Held, not sent: it is a post with `send_at`, the dialog closes and the composer is empty. The line, the sidebar's
	// row and the list appear when the hub's event arrives, not before.
	await expect(picker(page)).toBeHidden();
	await expect(composer(page)).toHaveValue("");
	expect(hub.scheduled).toHaveLength(1);
	expect(hub.scheduled[0]?.url()).toMatch(/\/v1\/threads\/msg_root\/replies$/);
	// "In 3 hours" from now: 13:30 in Amsterdam, on the whole minute (the picker rounds the hour choices down), however
	// far the clock that runs on has moved into the minute.
	expect(hub.scheduled[0]?.postDataJSON()).toEqual({
		body: "Restart the swarm once the limit resets.",
		send_at: "2026-12-16T12:30:00.000Z",
	});
	expect(hub.scheduled[0]?.headers()["idempotency-key"]).toBeTruthy();
	await expect(line(page)).toContainText("Scheduled (1)");
	await expect(line(page)).toContainText("Next: Today at 13:30");
	const nav = page.getByRole("navigation", { name: "Levels" });
	await expect(
		nav.getByRole("link", { name: /Scheduled/ }).getByLabel("Scheduled messages"),
	).toHaveText("1");
	await page.screenshot({ path: screenshotPath("309-scheduled-composer-line.png") });

	await line(page).getByRole("link", { name: "View" }).click();
	await expect(page).toHaveURL(/\/scheduled$/);
	await expect(page.getByRole("heading", { level: 1, name: "Scheduled" })).toBeVisible();
	const rows = rowsOf(page);
	await expect(rows).toHaveCount(1);
	await expect(rows).toContainText("#dev");
	await expect(rows).toContainText("Retry queue: two retries finish together");
	await expect(rows).toContainText("Restart the swarm once the limit resets.");
	await expect(rows.locator("time")).toContainText("Today at 13:30");

	// Edit the text and the time: the hub is asked at the version it read, and the row follows its event.
	await rows.getByRole("button", { name: "Edit" }).click();
	const edit = page.getByRole("dialog", { name: "Edit scheduled message" });
	await edit.getByRole("textbox", { name: "Message" }).fill("Restart the swarm, then the tests.");
	await edit.getByLabel("Time").fill("16:45");
	await edit.getByRole("button", { name: "Save" }).click();
	await expect(edit).toBeHidden();
	expect(hub.edits).toHaveLength(1);
	expect(hub.edits[0]?.headers()["if-match"]).toBe('"1"');
	expect(hub.edits[0]?.postDataJSON()).toEqual({
		body: "Restart the swarm, then the tests.",
		send_at: "2026-12-16T15:45:00.000Z",
	});
	await expect(rows).toContainText("Restart the swarm, then the tests.");
	await expect(rows.locator("time")).toContainText("Today at 16:45");

	// The time comes: the list says it is being sent, then the hub posts it, late, and it leaves the list.
	await page.clock.fastForward("06:30:00");
	await expect(rows.locator("time")).toContainText("Sending…");
	hub.postDue("sch_new1", true);
	await expect(page.getByText("Nothing scheduled.")).toBeVisible();
	await expect(nav.getByRole("link", { name: /Scheduled/ })).toHaveCount(0);

	// In the thread it says it was meant for 4:45 PM.
	await page.goBack();
	await expect(
		page.getByRole("list", { name: "Messages" }).getByText(/scheduled for .*4:45 PM/),
	).toBeVisible();
});

// The split Send button (#787): Send, and a chevron after it whose menu holds "Send later…" with its keys.
test("the chevron after Send opens with Enter, Space and ↓, and 'Send later…' opens the picker", async ({
	page,
}) => {
	const hub = await hubWith(page);
	await page.goto("/channels/dev/threads/msg_root");
	await composer(page).fill("Restart the swarm once the limit resets.");
	const send = page.getByRole("button", { name: "Send", exact: true });
	await expect(send).toBeEnabled();
	await expect(sendOptions(page)).toBeEnabled();

	// The chevron is the next stop after Send in the tab order, and it opens three ways.
	await composer(page).press("Tab");
	await expect(send).toBeFocused();
	await page.keyboard.press("Tab");
	await expect(sendOptions(page)).toBeFocused();
	const menu = page.getByRole("menu", { name: "More send options" });
	for (const key of ["Enter", "Space", "ArrowDown"]) {
		await page.keyboard.press(key);
		await expect(menu).toBeVisible();
		await expect(sendOptions(page)).toHaveAttribute("aria-expanded", "true");
		await page.keyboard.press("Escape");
		await expect(menu).toBeHidden();
		await expect(sendOptions(page)).toBeFocused();
	}

	// The item names its keys and runs `composer.sendLater`: the picker opens, nothing is sent yet.
	await page.keyboard.press("Enter");
	await expect(sendLaterItem(page).locator("kbd")).toHaveText(/(⇧|Shift).*Enter$/);
	// The menu is open a frame or two before Base UI moves the focus into it (~30ms): Enter before that lands on the
	// chevron, not on the item. Wait for the focus, the signal that the menu takes keys.
	await expect(sendLaterItem(page)).toBeFocused();
	await page.keyboard.press("Enter");
	await expect(picker(page)).toBeVisible();
	await expect(menu).toBeHidden();
	await picker(page).getByRole("button", { name: "In 1 hour" }).click();
	await picker(page).getByRole("button", { name: "Schedule" }).click();
	await expect(picker(page)).toBeHidden();
	expect(hub.scheduled).toHaveLength(1);
	await expect(composer(page)).toHaveValue("");
	// The empty composer disables both parts again.
	await expect(send).toBeDisabled();
	await expect(sendOptions(page)).toBeDisabled();
});

test("Enter still sends from the field, and the chevron's tooltip names it", async ({ page }) => {
	const replies: Request[] = [];
	await page.route("**/v1/threads/msg_root/replies", async (route) => {
		replies.push(route.request());
		await route.fulfill({ status: 202, json: {} });
	});
	await hubWith(page);
	await page.goto("/channels/dev/threads/msg_root");
	await composer(page).fill("Now, not later.");
	await sendOptions(page).hover();
	await expect(page.getByText("More send options", { exact: true })).toBeVisible();
	await composer(page).press("Enter");
	await expect.poll(() => replies.length).toBe(1);
	expect(replies[0]?.postDataJSON()).toEqual({ body: "Now, not later." });
});

// The composer with its menu open, in each theme (review material in apps/web/screenshots/; the component's baselines are
// the workshop's).
for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the split Send button with its menu open in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await hubWith(page);
		await page.goto("/channels/dev/threads/msg_root");
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await composer(page).fill("Restart the swarm once the limit resets.");
		await sendOptions(page).click();
		await expect(sendLaterItem(page)).toBeVisible();
		await page.mouse.move(0, 0);
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`787-split-send-${theme}.png`) });
	});
}

test("⌘⇧↵ opens the picker from the composer, and the picker keeps the 1 minute to 30 days limits", async ({
	page,
}) => {
	const hub = await hubWith(page);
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
	expect(hub.scheduled).toHaveLength(0);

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
	const hub = await hubWith(page);
	await page.goto("/channels/dev/threads/msg_root");
	await pick(page, "Not yet", "In 1 hour");
	await expect(picker(page).getByTestId("schedule-preview")).toHaveText("Goes out Today at 11:30.");
	await picker(page).getByRole("button", { name: "Cancel" }).click();
	await expect(picker(page)).toBeHidden();
	await expect(composer(page)).toHaveValue("Not yet");
	await expect(line(page)).toHaveCount(0);
	expect(hub.scheduled).toHaveLength(0);
});

test("what the hub refuses is said in the picker where it was asked, and the text stays", async ({
	page,
}) => {
	const hub = await hubWith(page, scheduledFixture("sch_held"));
	// Scheduling is refused: 50 are held already.
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_root/replies",
		(route) =>
			route.request().method() === "POST" && route.request().postDataJSON().send_at
				? route.fulfill({
						status: 409,
						contentType: "application/problem+json",
						json: {
							type: "about:blank",
							title: "Too many",
							status: 409,
							code: "too_many_scheduled_messages",
							hint: "Cancel one.",
						},
					})
				: route.fallback(),
	);
	await page.goto("/channels/dev/threads/msg_root");
	await pick(page, "One more", "In 1 hour");
	await picker(page).getByRole("button", { name: "Schedule" }).click();
	await expect(picker(page).getByRole("alert")).toHaveText(
		"You have 50 messages scheduled already. Send or cancel one first.",
	);
	await picker(page).getByRole("button", { name: "Cancel" }).click();
	await expect(composer(page)).toHaveValue("One more");

	// An edit that lost a race with another device: 412.
	await page.route(
		(url) => url.pathname === "/v1/scheduled-messages/sch_held",
		(route) =>
			route.request().method() === "PATCH"
				? route.fulfill({
						status: 412,
						contentType: "application/problem+json",
						json: {
							type: "about:blank",
							title: "Changed",
							status: 412,
							code: "scheduled_message_version_mismatch",
						},
					})
				: route.fallback(),
	);
	await line(page).getByRole("link", { name: "View" }).click();
	await rowsOf(page).getByRole("button", { name: "Reschedule" }).click();
	const move = page.getByRole("dialog", { name: "Reschedule" });
	await move.getByRole("button", { name: "In 1 hour" }).click();
	await move.getByRole("button", { name: "Reschedule" }).click();
	await expect(move.getByRole("alert")).toContainText("It changed since you opened it");
	expect(hub.edits).toHaveLength(0);
});

test("the Scheduled list: reschedule and send now", async ({ page }) => {
	const hub = await hubWith(
		page,
		scheduledFixture("sch_a", {
			body: "First: restart the swarm",
			send_at: "2026-12-16T12:30:00Z",
		}),
		scheduledFixture("sch_b", {
			body: "Second: check on the PR",
			send_at: "2026-12-17T08:00:00Z",
			kind: "new_thread",
			thread_id: "msg_sch_b",
		}),
	);
	await page.goto("/scheduled");
	const rows = rowsOf(page);
	await expect(rows).toHaveCount(2);
	// Soonest first; a thread says its title, a new one says it is new.
	await expect(rows.filter({ hasText: "First: restart" })).toContainText(
		"Retry queue: two retries finish together",
	);
	await expect(rows.filter({ hasText: "Second: check" })).toContainText("New thread");
	await expect(rows.filter({ hasText: "Second: check" })).toContainText("Tomorrow at 09:00");

	// Reschedule: only the time; the text stays. A time the hub would refuse stays in the dialog, in words.
	const second = rows.filter({ hasText: "Second: check" });
	await second.getByRole("button", { name: "Reschedule" }).click();
	const move = page.getByRole("dialog", { name: "Reschedule" });
	await expect(move.getByRole("textbox", { name: "Message" })).toHaveCount(0);
	await move.getByRole("button", { name: "At…" }).click();
	await move.getByLabel("Date").fill("2026-12-10");
	await move.getByRole("button", { name: "Reschedule" }).click();
	await expect(move.getByRole("alert")).toHaveText("Pick a time at least 1 minute from now.");
	await move.getByRole("button", { name: "In 1 hour" }).click();
	await move.getByRole("button", { name: "Reschedule" }).click();
	await expect(move).toBeHidden();
	// "In 1 hour" from now (11:30 in Amsterdam), on the whole minute.
	expect(hub.edits[0]?.postDataJSON()).toEqual({ send_at: "2026-12-16T10:30:00.000Z" });
	await expect(rows.filter({ hasText: "Second: check" })).toContainText("Today at 11:30");

	// Send now: the hub posts it, and it leaves the list with the message that carries its id.
	await rows.filter({ hasText: "Second: check" }).getByRole("button", { name: "Send now" }).click();
	await expect(rows).toHaveCount(1);
	expect(hub.sends).toHaveLength(1);
	expect(hub.sends[0]?.url()).toMatch(/\/scheduled-messages\/sch_b\/send$/);
});

test("Cancel asks first: it erases the text with no undo", async ({ page }) => {
	const hub = await hubWith(page, scheduledFixture("sch_a", { body: "First: restart the swarm" }));
	await page.goto("/scheduled");
	const rows = rowsOf(page);
	await expect(rows).toHaveCount(1);

	await rows.getByRole("button", { name: "Cancel" }).click();
	await expect(asking(page)).toBeVisible();
	await expect(asking(page)).toContainText("There is no undo.");
	await expect(asking(page)).toContainText("#dev");
	await expect(asking(page)).toContainText("First: restart the swarm");
	await animationsDone(page);
	await page.screenshot({ path: screenshotPath("309-scheduled-cancel-confirm.png") });

	// Keep it: nothing was asked of the hub.
	await asking(page).getByRole("button", { name: "Keep it" }).click();
	await expect(asking(page)).toBeHidden();
	await expect(rows).toHaveCount(1);
	expect(hub.cancels).toHaveLength(0);

	// The key asks too; confirming cancels it, and it leaves the list and the sidebar.
	await rows.getByText("First: restart the swarm").click();
	await page.keyboard.press("Shift+C");
	await expect(asking(page)).toBeVisible();
	expect(hub.cancels).toHaveLength(0);
	await asking(page).getByRole("button", { name: "Cancel and erase" }).click();
	await expect(page.getByText("Nothing scheduled.")).toBeVisible();
	expect(hub.cancels).toHaveLength(1);
	expect(hub.cancels[0]?.url()).toMatch(/\/scheduled-messages\/sch_a$/);
	await expect(
		page.getByRole("navigation", { name: "Levels" }).getByRole("link", { name: /Scheduled/ }),
	).toHaveCount(0);
});

test("the keys on the selected message: t reschedules, s sends now", async ({ page }) => {
	const hub = await hubWith(page, scheduledFixture("sch_a", { body: "Keys" }));
	await page.goto("/scheduled");
	const rows = rowsOf(page);
	await expect(rows).toHaveCount(1);
	await rows.getByText("Keys").click();
	await page.keyboard.press("t");
	await expect(page.getByRole("dialog", { name: "Reschedule" })).toBeVisible();
	await page.keyboard.press("Escape");
	await expect(page.getByRole("dialog", { name: "Reschedule" })).toBeHidden();
	await page.keyboard.press("s");
	await expect(page.getByText("Nothing scheduled.")).toBeVisible();
	expect(hub.sends).toHaveLength(1);
});

test("a message the hub could not post says why in plain words, and can only be cancelled", async ({
	page,
}) => {
	const hub = await hubWith(
		page,
		scheduledFixture("sch_ok", { body: "Still waiting", send_at: "2026-12-17T08:00:00Z" }),
		scheduledFixture("sch_late", {
			body: "Ping the reviewers before the freeze.",
			send_at: "2026-12-16T08:00:00Z",
			state: "failed",
			failure: { code: "schedule_overdue", message: "More than 24 hours late." },
		}),
	);
	await page.goto("/scheduled");
	const rows = rowsOf(page);
	await expect(rows).toHaveCount(2);
	const failed = rows.filter({ hasText: "Ping the reviewers" });
	await expect(rows.filter({ hasText: "Not sent." })).toHaveCount(1);
	await expect(failed).toContainText("Not sent.");
	await expect(failed).toContainText(
		"The hub was down at its time and it was more than a day late, so it wasn't sent.",
	);
	await expect(failed).toContainText("Was for Today at 09:00");
	for (const name of ["Edit", "Reschedule", "Send now"]) {
		await expect(failed.getByRole("button", { name })).toHaveCount(0);
	}
	// Its keys do nothing either.
	await failed.getByText("Ping the reviewers").click();
	await page.keyboard.press("e");
	await expect(page.getByRole("dialog")).toHaveCount(0);

	// A failure that arrives live changes the row in place.
	hub.fail("sch_ok", "thread_not_found", "thread not found");
	await expect(rows.filter({ hasText: "Not sent." })).toHaveCount(2);
	await expect(rows.filter({ hasText: "Still waiting" })).toContainText(
		"You can't see that thread any more, so there was nowhere to send it.",
	);

	// Cancel removes the text, after asking.
	await failed.getByRole("button", { name: "Cancel and erase the text" }).click();
	await expect(asking(page)).toContainText("Ping the reviewers before the freeze.");
	await asking(page).getByRole("button", { name: "Cancel and erase" }).click();
	await expect(rows).toHaveCount(1);
	expect(hub.cancels).toHaveLength(1);
});

// The list with a failed row, in each theme (review material in apps/web/screenshots/, not a baseline).
for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the list with a failed row in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await hubWith(
			page,
			scheduledFixture("sch_a", { body: "Restart the swarm once the limit resets." }),
			scheduledFixture("sch_late", {
				body: "Ping the reviewers before the freeze.",
				send_at: "2026-12-16T08:00:00Z",
				state: "failed",
				failure: { code: "schedule_overdue", message: "More than 24 hours late." },
			}),
		);
		await page.goto("/scheduled");
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await expect(rowsOf(page)).toHaveCount(2);
		await page.screenshot({ path: screenshotPath(`309-scheduled-list-failed-${theme}.png`) });
	});
}

test("an empty list says what lands here", async ({ page }) => {
	await hubWith(page);
	await page.goto("/scheduled");
	await expect(page.getByText("Nothing scheduled.")).toBeVisible();
	await expect(page.getByText(/choose Send later in its composer/)).toBeVisible();
});

// --- Send later's edit is the Markdown editor (ADR-0040, #820) ------------------------------------------------------------
// The text of a scheduled message, edited in the dialog of the Scheduled list: `↵` is a line and `⌘↵` does nothing (as in the
// textarea before): Save sends. On the rich field and on the textarea it draws first.

async function openEdit(page: Page, body = "Restart the swarm once the limit resets.") {
	const hub = await hubWith(
		page,
		scheduledFixture("sch_a", { body, send_at: "2026-12-16T12:30:00Z" }),
	);
	await page.goto("/scheduled");
	await rowsOf(page).getByRole("button", { name: "Edit" }).click();
	const edit = page.getByRole("dialog", { name: "Edit scheduled message" });
	return { hub, edit, field: edit.getByRole("textbox", { name: "Message" }) };
}

test("the text of a scheduled message: the field has the focus, `↵` is a line and `⌘↵` saves nothing (the textarea)", async ({
	page,
}) => {
	const { hub, edit, field } = await openEdit(page, "Start");
	await expect(editorIn(edit)).toHaveAttribute("data-implementation", "textarea");
	await expect(field).toBeFocused();
	await expect(field).toHaveValue("Start");
	await field.press(toEnd);
	await page.keyboard.press("Enter");
	await page.keyboard.type("more");
	await page.keyboard.press(`${mod}+Enter`);
	await expect(field).toHaveValue("Start\nmore");
	expect(hub.edits).toHaveLength(0);
	await edit.getByRole("button", { name: "Save" }).click();
	await expect(edit).toBeHidden();
	expect(hub.edits[0]?.postDataJSON()).toMatchObject({ body: "Start\nmore" });
});

test.describe("on the rich field", () => {
	test.use({ richEditor: true });

	test("the text comes in as Markdown, and a list, a code block and a link made with the toolbar are saved as Markdown", async ({
		page,
	}) => {
		const { hub, edit, field } = await openEdit(page, "Start with **this**");
		await expectRich(edit);
		await expect(field).toBeFocused();
		await expect(field.locator("strong")).toHaveText("this");
		await page.keyboard.press(`${mod}+a`);
		await page.keyboard.press("Backspace");
		await writeListCodeAndLink(page, edit, field);
		await page.keyboard.press(`${mod}+Enter`);
		expect(hub.edits).toHaveLength(0);
		await edit.getByRole("button", { name: "Save" }).click();

		await expect(edit).toBeHidden();
		expect(hub.edits).toHaveLength(1);
		expect(hub.edits[0]?.postDataJSON()).toMatchObject({ body: listCodeAndLink });
	});

	test("a body that is empty says so in words, on the field, and the text stays when it is refused", async ({
		page,
	}) => {
		const { hub, edit, field } = await openEdit(page, "Keep me");
		await expectRich(edit);
		await expect(field).toBeFocused();
		await page.keyboard.press(`${mod}+a`);
		await page.keyboard.press("Backspace");
		await expect(field).toHaveText("");
		await edit.getByRole("button", { name: "Save" }).click();
		await expect(edit.getByRole("alert")).toBeVisible();
		await expect(field).toHaveAttribute("aria-invalid", "true");
		await expect(field).toHaveAccessibleDescription(await edit.getByRole("alert").innerText());
		expect(hub.edits).toHaveLength(0);
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the rich edit field in ${theme}`, async ({ page }) => {
			await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
			const { edit } = await openEdit(page);
			await expectRich(edit);
			await page.keyboard.type(" Then **the tests**.");
			await animationsDone(page);
			await page.screenshot({ path: screenshotPath(`820-scheduled-edit-rich-${theme}.png`) });
		});
	}

	test("on a phone the toolbar sits below the field with 44px buttons, and Save is reachable without `↵`", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 390, height: 844 });
		const { hub, edit, field } = await openEdit(page, "one");
		await expectRich(edit);
		await field.click();
		await page.keyboard.press(toEnd);
		const toolbar = edit.getByRole("toolbar", { name: "Formatting" });
		const box = await field.boundingBox();
		const bar = await toolbar.boundingBox();
		expect((bar?.y ?? 0) > (box?.y ?? 0)).toBe(true);
		for (const name of ["Bold", "Bulleted list", "New paragraph"]) {
			const button = await toolbar.getByRole("button", { name }).boundingBox();
			expect(button?.height ?? 0).toBeGreaterThanOrEqual(44);
		}
		await toolbar.getByRole("button", { name: "New paragraph" }).click();
		await page.keyboard.type("two");
		await page.screenshot({ path: screenshotPath("820-scheduled-edit-rich-phone.png") });
		await edit.getByRole("button", { name: "Save" }).click();

		await expect(edit).toBeHidden();
		expect(hub.edits[0]?.postDataJSON()).toMatchObject({ body: "one\n\ntwo" });
	});
});
