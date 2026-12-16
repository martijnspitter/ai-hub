// Get started, the proof steps (#800): Set up your machine, Your agent is running, Test it, then All set. The hub doesn't
// send their read model yet, so a stand-in answers; it is on only where a spec (or a developer) chooses a scenario with
// `localStorage["ai-hub:onboarding-proof"]`, and these specs choose one each.
import { expect, type Page, test } from "./fixtures";
import {
	mockLiveEventStream,
	mockOnboarding,
	mockServerInfo,
	mockSession,
	onboardingOf,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const ran = (page: Page) =>
	page.evaluate(() => (window as unknown as { __hubCommands: string[] }).__hubCommands);

async function openChecklist(page: Page, scenario: string | null) {
	if (scenario) {
		await page.addInitScript(
			(name) => localStorage.setItem("ai-hub:onboarding-proof", name),
			scenario,
		);
	}
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockOnboarding(page, () => onboardingOf(["signed_in"]));
	await page.goto("/get-started");
	await expect(page.getByRole("heading", { level: 1, name: "Get started" })).toBeVisible();
}

const step = (page: Page, key: string) => page.locator(`[data-step="${key}"]`);

test("without a chosen scenario the checklist is the one the hub sends", async ({ page }) => {
	await openChecklist(page, null);
	await expect(step(page, "hub_login")).toContainText("Install hub and sign in with it");
	await expect(page.getByText("Set up your machine")).toHaveCount(0);
	await expect(page.getByText("Test it")).toHaveCount(0);
});

test("a new developer: the one command, nothing ticked, the test ready to send", async ({
	page,
}) => {
	await openChecklist(page, "fresh");
	// The proof steps replace the items they prove; Sign in stays.
	await expect(step(page, "signed_in")).toContainText("Done");
	await expect(step(page, "hub_login")).toHaveCount(0);
	await expect(step(page, "runner")).toHaveCount(0);

	const machine = step(page, "machine");
	await expect(machine).toContainText("To do");
	await expect(machine).toContainText("curl -fsSL https://hub.acme.test/install | sh");
	await expect(machine.getByRole("button", { name: "Copy" })).toBeVisible();
	const facts = machine.getByRole("list", { name: "What this step needs" }).getByRole("listitem");
	await expect(facts.filter({ hasText: "hub is signed in as you" })).toHaveAttribute(
		"data-ok",
		"false",
	);
	await expect(facts.filter({ hasText: "A machine is registered" })).toHaveAttribute(
		"data-ok",
		"false",
	);

	const agent = step(page, "agent");
	await expect(agent).toContainText("To do");
	await expect(agent).toContainText("Not seen yet");

	await expect(
		step(page, "test").getByRole("button", { name: "Send to your agent" }),
	).toBeEnabled();
	await expect(page.locator("[data-all-set]")).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("800-get-started-fresh.png"), fullPage: true });
});

test("a ✗ agent says which checks fail and how to fix each; it ticks only when all pass", async ({
	page,
}) => {
	await openChecklist(page, "broken");
	await expect(step(page, "machine")).toContainText("Done");
	const agent = step(page, "agent");
	await expect(agent).toContainText("Needs attention");
	await expect(agent).toContainText("Online");
	const checks = agent.getByRole("list", { name: "Checks on your machine" }).getByRole("listitem");
	await expect(checks).toHaveCount(4);
	const versions = checks.filter({ hasText: "hub and daemon versions match this hub" });
	await expect(versions).toHaveAttribute("data-ok", "false");
	await expect(versions).toContainText("hub 0.3.5 is older than this hub (0.4.0)");
	await expect(versions).toContainText("hub update");
	await expect(versions.getByRole("button", { name: "Copy" })).toBeVisible();
	await expect(checks.filter({ hasText: "The instructions hub gives your agent" })).toContainText(
		"hub skill install",
	);
	// A passing check has no fix.
	const harness = checks.filter({ hasText: "Your harness is found" });
	await expect(harness).toHaveAttribute("data-ok", "true");
	await expect(harness.getByRole("button", { name: "Copy" })).toHaveCount(0);
	await expect(page.locator("[data-all-set]")).toHaveCount(0);
});

test("an agent that stopped shows again: offline, last seen, and the command that starts it", async ({
	page,
}) => {
	await openChecklist(page, "offline");
	const agent = step(page, "agent");
	await expect(agent).toContainText("Needs attention");
	await expect(agent).toContainText("Offline");
	await expect(agent).toContainText("Last seen 14 min ago");
	await expect(agent).toContainText("hub daemon start");
});

test("test it: send the message, watch its stages, and end on All set", async ({ page }) => {
	await openChecklist(page, "ready");
	await expect(step(page, "machine")).toContainText("Done");
	await expect(step(page, "agent")).toContainText("Done");
	await expect(step(page, "agent")).toContainText("Online");
	await expect(step(page, "agent")).toContainText("adam-laptop · pi");

	const test = step(page, "test");
	const field = test.getByRole("textbox", { name: "Your first message to your agent" });
	await expect(field).toHaveValue(/^Hi! This is my first message/);
	await field.fill("Hello from my first day!");
	await test.getByRole("button", { name: "Send to your agent" }).click();

	// The stages come one after the other; the form is gone once the message is on its way.
	const stages = test.getByRole("list", { name: "Where your message is" }).getByRole("listitem");
	await expect(stages).toHaveCount(4);
	await expect(field).toHaveCount(0);
	await expect(stages.filter({ hasText: "Picked up by adam-laptop" })).toBeVisible();
	await expect(stages.filter({ hasText: /^Answered in \d+ s/ })).toBeVisible({ timeout: 15_000 });
	await expect(test).toContainText("Done");
	for (const state of await stages.evaluateAll((nodes) =>
		nodes.map((n) => n.getAttribute("data-state")),
	)) {
		expect(state).toBe("done");
	}
	expect(await ran(page)).toContain("test_onboarding");

	const allSet = page.locator("[data-all-set]");
	await expect(allSet).toContainText("You're all set");
	await expect(allSet).toContainText("Your agent answers you from your own machine.");
	await expect(allSet).toContainText("0.4.0");
	await expect(allSet).toContainText("adam-laptop");
	await expect(allSet).toContainText("pi");
	await page.screenshot({ path: screenshotPath("800-get-started-all-set.png"), fullPage: true });
});

test("test it: a stage that stalls says why and what to run", async ({ page }) => {
	await openChecklist(page, "offline");
	const test = step(page, "test");
	await test.getByRole("button", { name: "Send to your agent" }).click();
	const stall = test.getByRole("alert");
	await expect(stall).toContainText("Your machine is offline");
	await expect(stall).toContainText("hub daemon status");
	const stages = test.getByRole("list", { name: "Where your message is" }).getByRole("listitem");
	await expect(stages.filter({ hasText: "Waiting for your machine" })).toHaveAttribute(
		"data-state",
		"stalled",
	);
	await expect(test).toContainText("Needs attention");
	await expect(page.locator("[data-all-set]")).toHaveCount(0);
});
