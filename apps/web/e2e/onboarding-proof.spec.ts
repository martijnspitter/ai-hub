// Get started, the proof steps (#800): Set up your machine, Your agent is running, Test it, then All set. The hub decides
// every ✓ (`get_onboarding_proof`); these specs play the hub: the proof is whatever the test says now, and it moves when
// the event stream brings an event that can change it (never by polling) or when the person comes back to the tab.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	directConversation,
	freshProof,
	message,
	messagePosted,
	mockCreateConversation,
	mockLiveEventStream,
	mockOnboarding,
	mockOnboardingProof,
	mockPost,
	mockServerInfo,
	mockSession,
	onboardingOf,
} from "./hub-mocks";
import {
	brokenProof,
	doneProof,
	offlineProof,
	readyProof,
	runner,
	runnerPresenceChanged,
	sessionHeld,
	sessionStarted,
	testing,
} from "./proof-mocks";
import { screenshotPath } from "./screenshots";

type Proof = Parameters<typeof mockOnboardingProof>[1] extends () => infer P ? P : never;

/** Opens the checklist with the hub saying `proof` now; the returned `hub` changes what it says, `stream` publishes events. */
async function openChecklist(page: Page, proof: Proof) {
	const hub = { proof };
	await mockServerInfo(page);
	await mockSession(page);
	const stream = await mockLiveEventStream(page);
	await mockOnboarding(page, () => onboardingOf(["signed_in"]));
	const calls = await mockOnboardingProof(page, () => hub.proof);
	await page.goto("/get-started");
	await expect(page.getByRole("heading", { level: 1, name: "Get started" })).toBeVisible();
	return { hub, stream, calls };
}

const step = (page: Page, key: string) => page.locator(`[data-step="${key}"]`);
const stagesOf = (page: Page) =>
	step(page, "test").getByRole("list", { name: "Where your message is" }).getByRole("listitem");

test("a new developer: the one command, nothing ticked, the test ready to send", async ({
	page,
}) => {
	await openChecklist(page, freshProof);
	// The proof steps replace the items they prove; Sign in stays.
	await expect(step(page, "signed_in")).toContainText("Done");
	await expect(step(page, "hub_login")).toHaveCount(0);
	await expect(step(page, "runner")).toHaveCount(0);
	await expect(step(page, "first_answer")).toHaveCount(0);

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

test("a hub that isn't a release build has nothing to install: the step says to build hub from source", async ({
	page,
}) => {
	await openChecklist(page, {
		...freshProof,
		machine: { ...freshProof.machine, install_command: null },
	});
	const machine = step(page, "machine");
	await expect(machine).toContainText("This hub isn't a release build");
	await expect(machine).toContainText("make install");
	await expect(machine).not.toContainText("curl");
});

test("the machine step is ✓ once the CLI signed in and a runner registered", async ({ page }) => {
	await openChecklist(page, readyProof);
	const machine = step(page, "machine");
	await expect(machine).toContainText("Done");
	await expect(machine.getByRole("button", { name: "Copy" })).toHaveCount(0);
	const facts = machine.getByRole("list", { name: "What this step needs" }).getByRole("listitem");
	for (const ok of await facts.evaluateAll((nodes) =>
		nodes.map((n) => n.getAttribute("data-ok")),
	)) {
		expect(ok).toBe("true");
	}
});

test("a ✗ agent says which checks fail and how to fix each; it ticks only when all pass", async ({
	page,
}) => {
	const { hub, stream } = await openChecklist(page, brokenProof);
	await expect(step(page, "machine")).toContainText("Done");
	const agent = step(page, "agent");
	await expect(agent).toContainText("Needs attention");
	await expect(agent).toContainText("Online");
	await expect(agent).toContainText("adam-laptop · pi");
	const checks = agent.getByRole("list", { name: "Checks on your machine" }).getByRole("listitem");
	await expect(checks).toHaveCount(4);
	const versions = checks.filter({ hasText: "hub and daemon versions match this hub" });
	await expect(versions).toHaveAttribute("data-ok", "false");
	await expect(versions).toContainText("Your daemon is version 0.3.5 and this hub is 0.4.0.");
	await expect(versions).toContainText("curl -fsSL https://hub.acme.test/install | sh");
	await expect(versions.getByRole("button", { name: "Copy" })).toBeVisible();
	const skill = checks.filter({ hasText: "The instructions hub gives your agent" });
	await expect(skill).toContainText("hub skill install");
	// A passing check has no fix.
	const harness = checks.filter({ hasText: "Your harness is found" });
	await expect(harness).toHaveAttribute("data-ok", "true");
	await expect(harness.getByRole("button", { name: "Copy" })).toHaveCount(0);
	await expect(page.locator("[data-all-set]")).toHaveCount(0);

	// The person fixes it; the daemon reports its setup again, the hub records it, and the step ticks by itself.
	hub.proof = readyProof;
	stream.publish({
		...runnerPresenceChanged(1, "idle"),
		type: "runner.inventory_reported",
		payload: {
			runner_id: runner.id,
			agent_id: annasAgent.id,
			harnesses: ["pi"],
			repos: [],
		},
	});
	await expect(agent).toContainText("Done");
	await expect(agent).not.toContainText("hub skill install");
});

test("an agent that stopped shows again: offline, last seen", async ({ page }) => {
	await openChecklist(page, offlineProof);
	const agent = step(page, "agent");
	await expect(agent).toContainText("Needs attention");
	await expect(agent).toContainText("Offline");
	await expect(agent).toContainText("Last seen 14 min ago");
});

test("a step that was ✓ shows again while the page is open when the machine goes offline", async ({
	page,
}) => {
	const { hub, stream } = await openChecklist(page, readyProof);
	await expect(step(page, "agent")).toContainText("Done");
	hub.proof = offlineProof;
	stream.publish(runnerPresenceChanged(1, "offline"));
	await expect(step(page, "agent")).toContainText("Needs attention");
	await expect(step(page, "agent")).toContainText("Offline");
});

test("test it: send the message, watch its stages as events arrive, and end on All set", async ({
	page,
}) => {
	const conversation = directConversation("spc_self", [anna, annasAgent]);
	const created = await mockCreateConversation(page, conversation);
	const sent = {
		...message("msg_test", "msg_test", anna, "", "2026-12-16T10:30:00Z"),
		channel_id: "spc_self",
	};
	const posts = await mockPost(page, "/v1/conversations/spc_self/messages", ({ body }) => ({
		...sent,
		body,
	}));
	const { hub, stream, calls } = await openChecklist(page, readyProof);
	await expect(step(page, "agent")).toContainText("adam-laptop · pi");

	const test = step(page, "test");
	const field = test.getByRole("textbox", { name: "Your first message to your agent" });
	await expect(field).toHaveValue(/^Hi! This is my first message/);
	await field.fill("Hello from my first day!");
	hub.proof = testing({ stage: "waiting_for_machine" });
	await test.getByRole("button", { name: "Send to your agent" }).click();

	// It is a normal message from Anna to her agent: the conversation with it, and a message in it. No new verb.
	await expect.poll(() => posts.length).toBe(1);
	expect(created[0]?.postDataJSON()).toEqual({ participants: ["anna/agent"] });
	expect(posts[0]?.postDataJSON()).toEqual({ body: "Hello from my first day!" });

	// The stages come as the hub moves the proof; the form is gone once the message is on its way.
	await expect(stagesOf(page)).toHaveCount(4);
	await expect(field).toHaveCount(0);
	await expect(stagesOf(page).filter({ hasText: "Waiting for your machine" })).toHaveAttribute(
		"data-state",
		"current",
	);

	// Nothing polls: the proof is read again only when an event says it may have changed.
	const before = calls.reads;
	hub.proof = testing({ stage: "picked_up", runner });
	stream.publish(sessionStarted(1, "msg_test"));
	await expect(stagesOf(page).filter({ hasText: "Picked up by adam-laptop" })).toBeVisible();
	expect(calls.reads).toBeGreaterThan(before);

	hub.proof = testing({ stage: "working", runner });
	stream.publish(sessionHeld(2, "msg_test"));
	await expect(stagesOf(page).filter({ hasText: "Your agent is working" })).toHaveAttribute(
		"data-state",
		"current",
	);

	hub.proof = doneProof;
	stream.publish(
		messagePosted(3, { ...sent, id: "msg_answer", author: annasAgent, body: "Hello!" }),
	);
	await expect(stagesOf(page).filter({ hasText: "Answered in 4 s" })).toBeVisible();
	await expect(test).toContainText("Done");
	for (const state of await stagesOf(page).evaluateAll((nodes) =>
		nodes.map((n) => n.getAttribute("data-state")),
	)) {
		expect(state).toBe("done");
	}

	const allSet = page.locator("[data-all-set]");
	await expect(allSet).toContainText("You're all set");
	await expect(allSet).toContainText("Your agent answers you from your own machine.");
	await expect(allSet).toContainText("0.4.0");
	await expect(allSet).toContainText("adam-laptop");
	await expect(allSet).toContainText("pi");
	await page.screenshot({ path: screenshotPath("800-get-started-all-set.png"), fullPage: true });
});

test("test it: a message the hub refuses says so and can be sent again", async ({ page }) => {
	await mockCreateConversation(page, directConversation("spc_self", [anna, annasAgent]));
	await mockPost(page, "/v1/conversations/spc_self/messages", () => ({
		problem: {
			type: "about:blank",
			title: "Rejected",
			status: 422,
			code: "secret_detected",
			hint: "Take the secret out.",
		},
	}));
	await openChecklist(page, readyProof);
	const test = step(page, "test");
	await test.getByRole("button", { name: "Send to your agent" }).click();
	await expect(test.getByRole("alert")).toContainText("Couldn't send it. Try again.");
	await expect(test.getByRole("button", { name: "Send to your agent" })).toBeEnabled();
	await expect(stagesOf(page)).toHaveCount(0);
});

test("test it: a stage that stalls says why and what to run (the machine is offline)", async ({
	page,
}) => {
	await openChecklist(
		page,
		testing(
			{
				stage: "waiting_for_machine",
				stall: {
					reason: "machine_offline",
					stage: "waiting_for_machine",
					error: null,
					ask_id: null,
				},
			},
			offlineProof,
		),
	);
	const test = step(page, "test");
	const stall = test.getByRole("alert");
	await expect(stall).toContainText("Your machine is offline");
	await expect(stall).toContainText("hub daemon status");
	await expect(stagesOf(page).filter({ hasText: "Waiting for your machine" })).toHaveAttribute(
		"data-state",
		"stalled",
	);
	await expect(test).toContainText("Needs attention");
	await expect(page.locator("[data-all-set]")).toHaveCount(0);
});

test("test it: a failed session shows its error, and goes when the turn picks the message up again", async ({
	page,
}) => {
	const { hub, stream } = await openChecklist(
		page,
		testing({
			stage: "picked_up",
			runner,
			stall: {
				reason: "session_failed",
				stage: "picked_up",
				error: "pi: 401 invalid credentials",
				ask_id: null,
			},
		}),
	);
	const stall = step(page, "test").getByRole("alert");
	await expect(stall).toContainText("Your agent's session failed");
	await expect(stall).toContainText("pi: 401 invalid credentials");
	await expect(stall).toContainText("hub doctor");
	await expect(stagesOf(page).filter({ hasText: "Picked up by adam-laptop" })).toHaveAttribute(
		"data-state",
		"stalled",
	);

	hub.proof = testing({ stage: "working", runner });
	stream.publish(sessionHeld(1, "msg_test"));
	await expect(step(page, "test").getByRole("alert")).toHaveCount(0);
	await expect(stagesOf(page).filter({ hasText: "Your agent is working" })).toHaveAttribute(
		"data-state",
		"current",
	);
});

test("test it: a usage limit points to the ask in the inbox", async ({ page }) => {
	await openChecklist(
		page,
		testing({
			stage: "working",
			runner,
			stall: { reason: "usage_limit", stage: "working", error: null, ask_id: "ask_limit" },
		}),
	);
	const stall = step(page, "test").getByRole("alert");
	await expect(stall).toContainText("Your agent hit a usage limit");
	await expect(stall.getByRole("link", { name: "Open your inbox" })).toHaveAttribute(
		"href",
		"/inbox",
	);
});

test("coming back to the tab reads the proof again (a hub login in the terminal leaves no event)", async ({
	page,
}) => {
	const { hub, calls } = await openChecklist(page, freshProof);
	await expect(step(page, "machine")).toContainText("To do");
	const before = calls.reads;

	hub.proof = readyProof;
	await page.evaluate(() => {
		Object.defineProperty(document, "visibilityState", { value: "hidden", configurable: true });
		document.dispatchEvent(new Event("visibilitychange"));
	});
	await page.evaluate(() => {
		Object.defineProperty(document, "visibilityState", { value: "visible", configurable: true });
		document.dispatchEvent(new Event("visibilitychange"));
	});
	await expect(step(page, "machine")).toContainText("Done");
	expect(calls.reads).toBeGreaterThan(before);
});
