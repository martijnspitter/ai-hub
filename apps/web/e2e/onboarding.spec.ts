// Onboarding S1 (#260): on an empty hub the home page offers the "Get started" checklist, the empty states point to it,
// and its items tick themselves from the event stream (and when the person comes back from the terminal).
import { expect, test } from "./fixtures";
import {
	hubEvent,
	messagePostedPayload,
	mockChannels,
	mockLiveEventStream,
	mockOnboarding,
	mockRunners,
	mockServerInfo,
	mockSession,
	mockThreadSessions,
	mockWakeGrants,
	onboardingOf,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const day1 = onboardingOf(["signed_in"], { admin: true });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
});

test("an empty hub offers the checklist from the home page, with the hub's own commands", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	const calls = await mockOnboarding(page, () => day1);

	await page.goto("/");
	const card = page.getByRole("region", { name: "Get started" });
	await expect(card).toContainText("1 of 5 steps done");
	await expect(card).toContainText("Next: Install hub and sign in with it");
	await card.getByRole("link", { name: "Continue" }).click();

	await expect(page).toHaveURL(/\/get-started$/);
	await expect(page.getByRole("heading", { level: 1, name: "Get started" })).toBeVisible();
	const steps = page.getByRole("list", { name: "Steps", exact: true }).getByRole("listitem");
	await expect(steps).toHaveCount(5);
	await expect(steps.nth(0)).toContainText("Sign in");
	await expect(steps.nth(0)).toContainText("Done");
	await expect(steps.nth(1)).toContainText("To do");
	// The commands come from the hub: its URL is in them, nothing is hard-coded in the app.
	await expect(steps.nth(1)).toContainText("hub login --server https://hub.acme.test");
	await expect(steps.nth(2)).toContainText("hub daemon login --server https://hub.acme.test");
	const more = page.getByRole("list", { name: "More steps", exact: true }).getByRole("listitem");
	await expect(more).toHaveCount(3);
	await expect(more.nth(2)).toContainText("Invite your team");
	expect(calls.reads).toBeGreaterThan(0);
	await page.screenshot({ path: screenshotPath("260-get-started.png"), fullPage: true });
});

test("the empty states say what is missing and point to the checklist", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockOnboarding(page, () => day1);

	// My agent: the agent isn't running yet, and the button leads to the checklist.
	await page.goto("/me");
	await expect(page.getByText("Your agent is not running yet.")).toBeVisible();
	await page.getByRole("link", { name: "Connect your machine" }).click();
	await expect(page).toHaveURL(/\/get-started$/);

	// The inbox on day one explains itself instead of congratulating.
	await page.goto("/inbox");
	await expect(page.getByText("Your inbox collects asks, mentions and replies")).toBeVisible();
	await expect(page.getByText("Inbox zero")).toHaveCount(0);

	// My agent: no runner yet, so the commands that connect one, from the hub, each with a copy button.
	await mockRunners(page, []);
	await mockThreadSessions(page, []);
	await mockWakeGrants(page);
	await page.goto("/sessions");
	await expect(page.locator("body")).toContainText(
		"hub daemon login --server https://hub.acme.test",
	);
	await expect(page.locator("body")).toContainText(
		"hub daemon --harness pi --server https://hub.acme.test",
	);
	await expect(page.getByRole("button", { name: "Copy" }).first()).toBeVisible();

	await page.screenshot({ path: screenshotPath("260-empty-states.png"), fullPage: true });
});

test("items tick live from the event stream, and the checklist goes when the required ones are done", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	let current = day1;
	await mockOnboarding(page, () => current);

	await page.goto("/get-started");
	const step = (key: string) => page.locator(`[data-step="${key}"]`);
	await expect(step("runner")).toHaveAttribute("data-done", "false");

	// A runner registers for her agent: the event says so, and the checklist is read again.
	current = onboardingOf(["signed_in", "hub_login", "runner"], { admin: true });
	stream.publish(
		hubEvent(1, "runner.registered", "runner:run_1", {
			runner_id: "run_1",
			agent_id: "agt_anna",
			user_id: "usr_anna",
			name: "laptop",
			public_key: "pk-laptop",
		}),
	);
	await expect(step("runner")).toHaveAttribute("data-done", "true");
	await expect(step("hub_login")).toHaveAttribute("data-done", "true");
	await expect(page.getByRole("status").filter({ hasText: "steps done" })).toHaveText(
		"3 of 5 steps done",
	);

	current = onboardingOf(["signed_in", "hub_login", "runner", "first_message"], { admin: true });
	stream.publish(
		hubEvent(2, "message.posted", "thread:msg_1", messagePostedPayload("msg_1", "msg_1")),
	);
	await expect(step("first_message")).toHaveAttribute("data-done", "true");
	await expect(step("first_answer")).toHaveAttribute("data-done", "false");

	current = onboardingOf(["signed_in", "hub_login", "runner", "first_message", "first_answer"], {
		admin: true,
	});
	stream.publish(
		hubEvent(3, "message.posted", "thread:msg_1", messagePostedPayload("msg_2", "msg_1")),
	);
	await expect(page.getByRole("status").filter({ hasText: "all set" })).toBeVisible();

	// Done: the home page no longer offers it.
	await page.goto("/");
	await expect(page.getByRole("heading", { level: 1, name: "Work in progress" })).toBeVisible();
	await expect(page.getByRole("region", { name: "Get started" })).toHaveCount(0);
});

test("coming back from the terminal reads the checklist again (hub login leaves no event)", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	let current = day1;
	await mockOnboarding(page, () => current);

	await page.goto("/get-started");
	const login = page.locator('[data-step="hub_login"]');
	await expect(login).toHaveAttribute("data-done", "false");

	current = onboardingOf(["signed_in", "hub_login"], { admin: true });
	// The tab was in the background while the person ran hub login, and is in view again.
	await page.evaluate(() => {
		Object.defineProperty(document, "visibilityState", { value: "hidden", configurable: true });
		document.dispatchEvent(new Event("visibilitychange"));
	});
	await page.evaluate(() => {
		Object.defineProperty(document, "visibilityState", { value: "visible", configurable: true });
		document.dispatchEvent(new Event("visibilitychange"));
	});
	await expect(login).toHaveAttribute("data-done", "true");
});

test("dismissing hides the checklist from the home page; the page keeps working", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	let current = day1;
	const calls = await mockOnboarding(page, () => current);

	await page.goto("/");
	await expect(page.getByRole("region", { name: "Get started" })).toBeVisible();
	await page.goto("/get-started");
	await page.getByRole("button", { name: "Hide this checklist" }).click();
	await expect.poll(() => calls.dismissals).toBe(1);

	// The hub says it was dismissed through the event stream; the checklist is read again.
	current = onboardingOf(["signed_in"], { admin: true, dismissed: true });
	stream.publish(
		hubEvent(1, "onboarding.dismissed", "onboarding:usr_anna", { user_id: "usr_anna" }),
	);
	await expect(page.getByText("You hid this checklist from the home page.")).toBeVisible();
	await expect(page.getByRole("button", { name: "Hide this checklist" })).toHaveCount(0);

	await page.goto("/");
	await expect(page.getByRole("heading", { level: 1, name: "Work in progress" })).toBeVisible();
	await expect(page.getByRole("region", { name: "Get started" })).toHaveCount(0);
});

test("the channel step opens the channels view of the command centre", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockOnboarding(page, () => day1);
	await mockChannels(page, []);

	await page.goto("/get-started");
	const step = page.locator('[data-step="channel"]');
	await step.getByRole("button", { name: "Browse channels" }).click();

	const palette = page.getByRole("dialog", { name: "Command centre" });
	await expect(palette.getByText("Channels", { exact: true })).toBeVisible();
	await expect(palette.getByRole("combobox", { name: "Show" })).toBeVisible();
});
