// My agent (#16): its presence in conversations with agents (offline · queued), and the cockpit with its runners
// and thread sessions, kept current by the event stream.

import type { components } from "../src/shared/api/schema.gen";
import { expect, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	directConversation,
	hubEvent,
	mockAgentPresence,
	mockConversations,
	mockConversationThreads,
	mockLiveEventStream,
	mockRunners,
	mockServerInfo,
	mockSession,
	mockThreadSessions,
	mockUsers,
	mockWakeGrants,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Actor = components["schemas"]["Actor"];
type Runner = components["schemas"]["Runner"];
type ThreadSession = components["schemas"]["ThreadSession"];
type RunnerPresence = components["schemas"]["RunnerPresence"];
type WakeGrant = components["schemas"]["WakeGrant"];

const bobsAgent: Actor = {
	type: "agent",
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Bob's agent",
	on_behalf_of: bob,
};

const laptop: Runner = {
	id: "run_laptop",
	agent_id: annasAgent.id,
	name: "hub daemon on anna-mbp",
	presence: "idle",
	presence_changed_at: "2026-12-01T10:30:00Z",
	harnesses: ["claude-code", "pi"],
	repos: ["github.com/acme/web-app"],
	isolation: { name: "nono", version: "0.83.0" },
	keep_awake: false,
	keeping_awake: false,
	setup: { version: "", checks: [] },
	health: { ok: true, checks: [] },
	can_serve: [],
	can_open_views: [],
	managed_clones_bytes: 0,
	registered_at: "2026-12-01T10:00:00Z",
	last_seen_at: "2026-12-01T10:31:00Z",
};

const idleSession: ThreadSession = {
	id: "ses_1",
	agent: annasAgent,
	thread_id: "msg_01jd7k6n9fexbr5q2w8y3zt4hq",
	harness: "claude-code",
	resume_id: "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93",
	mode: "talk",
	state: "idle",
	holder: null,
	held_until: null,
	repo: "github.com/acme/web-app",
	runner_id: "run_01jd7k6n9fexbr5q2w8y3zt4hr",
	stop_requested: false,
	created_at: "2026-12-01T10:31:00Z",
	updated_at: "2026-12-01T10:33:40Z",
};

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
});

test("a conversation with an offline agent says its messages are queued, and updates when a runner connects", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const presence: Record<string, RunnerPresence> = { agt_bob: "offline" };
	const asked = await mockAgentPresence(page, (id) => presence[id] ?? "offline");
	const dm = directConversation("spc_bob", [anna, bob, bobsAgent]);
	await mockConversations(page, [dm]);
	await mockConversationThreads(page, "spc_bob", []);

	await page.goto("/direct/spc_bob");
	const badge = page.getByLabel("Presence of Bob's agent");
	await expect(badge).toHaveText("offline · queued");
	await expect(badge).toHaveAttribute("title", /wait in its inbox until one connects/);
	// Only agents get a presence: not Bob, not you.
	await expect(page.getByLabel(/^Presence of /)).toHaveCount(1);

	// Bob's runner connects: the stream says so, and the presence is read again.
	presence.agt_bob = "working";
	stream.publish(
		hubEvent(1, "runner.presence_changed", "runner:run_bob", {
			runner_id: "run_bob",
			agent_id: "agt_bob",
			presence: "working",
		}),
	);
	await expect(badge).toHaveText("working");
	expect(asked.filter((id) => id === "agt_bob").length).toBeGreaterThanOrEqual(2);
});

test("an agent without a runner says it is offline · no runner, and updates when one registers", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	let since: string | null = null;
	await mockAgentPresence(
		page,
		() => "offline",
		() => since,
	);
	const dm = directConversation("spc_bob", [anna, bob, bobsAgent]);
	await mockConversations(page, [dm]);
	await mockConversationThreads(page, "spc_bob", []);

	await page.goto("/direct/spc_bob");
	const badge = page.getByLabel("Presence of Bob's agent");
	await expect(badge).toHaveText("offline · no runner");
	await expect(badge).toHaveAttribute("title", /no runner/);

	// Bob registers a runner: still offline, but messages are queued for it now.
	since = "2026-12-01T11:00:00Z";
	stream.publish(
		hubEvent(1, "runner.registered", "runner:run_bob", {
			runner_id: "run_bob",
			agent_id: "agt_bob",
			user_id: "usr_bob",
			name: "bob-laptop",
			public_key: "pk-bob-laptop",
		}),
	);
	await expect(badge).toHaveText("offline · queued");
});

test("your own agent's presence shows in your conversation with it", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockAgentPresence(page, () => "idle");
	const self = directConversation("spc_self", [anna, annasAgent]);
	await mockConversations(page, [self]);
	await mockConversationThreads(page, "spc_self", []);

	await page.goto("/me");
	await expect(page.getByLabel("Presence of Anna's agent")).toHaveText("idle");
});

test("the cockpit lists your agent's runners and sessions, and follows them live", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockAgentPresence(page, () => "idle");
	await mockRunners(page, [laptop]);
	await mockThreadSessions(page, [idleSession]);
	await mockWakeGrants(page);

	await page.goto("/");
	await page.getByRole("link", { name: "Sessions" }).click();
	await expect(page).toHaveURL(/\/sessions$/);
	await expect(page.getByRole("heading", { level: 1, name: "Sessions" })).toBeVisible();
	await expect(page.getByLabel("Presence of your agent")).toHaveText("idle");

	const runners = page.getByRole("list", { name: "Runners" });
	await expect(runners.getByRole("listitem")).toHaveCount(1);
	await expect(runners).toContainText("hub daemon on anna-mbp");
	await expect(runners).toContainText("claude-code, pi");
	await expect(runners).toContainText("nono 0.83.0");
	await expect(runners).toContainText("github.com/acme/web-app");

	const sessions = page.getByRole("list", { name: "Sessions" });
	await expect(sessions).toContainText(`Thread ${idleSession.thread_id}`);
	await expect(sessions).toContainText("claude-code · talk mode");
	await expect(sessions).toContainText("acme/web-app");
	await expect(sessions.getByRole("listitem").first()).toContainText("idle");

	// A wake-up: the runner works, a new session starts and is held; the old one ends.
	const heldUntil = new Date(Date.now() + 120_000).toISOString();
	stream.publish(
		hubEvent(1, "runner.presence_changed", "runner:run_laptop", {
			runner_id: "run_laptop",
			agent_id: annasAgent.id,
			presence: "working",
		}),
		hubEvent(2, "thread_session.started", "thread_session:ses_2", {
			session_id: "ses_2",
			agent_id: annasAgent.id,
			thread_id: "msg_new",
			harness: "pi",
			resume_id: "r2",
			mode: "talk",
			holder: "hub-daemon@anna-mbp/4711",
			held_until: heldUntil,
		}),
		hubEvent(3, "thread_session.released", "thread_session:ses_1", {
			session_id: "ses_1",
			agent_id: annasAgent.id,
			state: "ended",
		}),
	);
	await expect(runners).toContainText("working");
	await expect(sessions.getByRole("listitem")).toHaveCount(2);
	const newest = sessions.getByRole("listitem").first();
	await expect(newest).toContainText("Thread msg_new");
	await expect(newest).toContainText("starting");
	await expect(newest).toContainText("held by hub-daemon@anna-mbp/4711");
	await expect(sessions.getByRole("listitem").last()).toContainText("ended");

	// Revoking the runner removes it.
	stream.publish(
		hubEvent(4, "runner.revoked", "runner:run_laptop", {
			runner_id: "run_laptop",
			agent_id: annasAgent.id,
		}),
	);
	await expect(page.getByText("No runner yet.")).toBeVisible();
});

test("the cockpit lists your thread grants and revokes one; a new grant is read again (#156)", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockAgentPresence(page, () => "idle");
	await mockRunners(page, []);
	await mockThreadSessions(page, []);
	const fromBob: WakeGrant = {
		id: "wgr_bob",
		agent: annasAgent,
		thread_id: "msg_flaky",
		sender: bob,
		ask_id: "ask_1",
		created_at: new Date().toISOString(),
		expires_at: new Date(Date.now() + 86_400_000).toISOString(),
	};
	let grants: WakeGrant[] = [fromBob];
	const revoked = await mockWakeGrants(page, () => grants);

	await page.goto("/sessions");
	const list = page.getByRole("list", { name: "Thread grants" });
	await expect(list.getByRole("listitem")).toHaveCount(1);
	await expect(list).toContainText("Bob (@bob)");
	await expect(list).toContainText("Thread msg_flaky");
	await expect(list).toContainText("expires");

	// Revoking asks the hub; the grant leaves the list when the stream says it was revoked.
	await list.getByRole("button", { name: "Revoke" }).click();
	await expect.poll(() => revoked).toEqual(["wgr_bob"]);
	stream.publish(
		hubEvent(1, "wake.grant_revoked", "wake_grant:wgr_bob", {
			grant_id: "wgr_bob",
			agent_id: annasAgent.id,
			owner_id: anna.id,
		}),
	);
	await expect(
		page.getByText("No thread grants. Approve a wake-up for its thread to make one."),
	).toBeVisible();

	// A new grant names its sender by id only: the cockpit reads the grants again.
	grants = [
		{
			...fromBob,
			id: "wgr_carol",
			sender: { ...bob, id: "usr_carol", handle: "carol", display_name: "Carol" },
		},
	];
	stream.publish(
		hubEvent(2, "wake.grant_created", "wake_grant:wgr_carol", {
			grant_id: "wgr_carol",
			agent_id: annasAgent.id,
			owner_id: anna.id,
			thread_id: "msg_flaky",
			sender_id: "usr_carol",
			ask_id: "ask_2",
			expires_at: fromBob.expires_at,
		}),
	);
	await expect(list).toContainText("Carol (@carol)");
});

test("the keep-awake switch is off by default, sends set_runner_settings and shows on after the event", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockAgentPresence(page, () => "idle");
	await mockRunners(page, [laptop]);
	await mockThreadSessions(page, []);
	await mockWakeGrants(page);
	const bodies: unknown[] = [];
	let release: () => void = () => {};
	const held = new Promise<void>((resolve) => {
		release = resolve;
	});
	await page.route(
		(url) => url.pathname === "/v1/runners/run_laptop/settings",
		async (route) => {
			bodies.push(route.request().postDataJSON());
			await held;
			await route.fulfill({ json: { ...laptop, keep_awake: true } });
		},
	);

	await page.goto("/sessions");
	const runner = page.getByRole("list", { name: "Runners" }).getByRole("listitem");
	const toggle = runner.getByRole("switch", {
		name: "Keep this computer awake while my agent works",
	});
	await expect(toggle).not.toBeChecked();
	await expect(runner).toContainText("Closing the lid can still put a laptop to sleep.");

	await toggle.click();
	await expect(toggle).toBeDisabled();
	release();
	expect(bodies).toEqual([{ keep_awake: true }]);
	// The real state arrives through the event stream.
	stream.publish(
		hubEvent(1, "runner.keep_awake_set", "runner:run_laptop", {
			runner_id: "run_laptop",
			agent_id: annasAgent.id,
			keep_awake: true,
		}),
	);
	await expect(toggle).toBeEnabled();
	await expect(toggle).toBeChecked();
});

test("a failed keep-awake change shows the hub's hint and leaves the switch off", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await mockAgentPresence(page, () => "idle");
	await mockRunners(page, [laptop]);
	await mockThreadSessions(page, []);
	await mockWakeGrants(page);
	await page.route(
		(url) => url.pathname === "/v1/runners/run_laptop/settings",
		(route) =>
			route.fulfill({
				status: 404,
				contentType: "application/problem+json",
				json: {
					type: "about:blank",
					title: "Runner not found",
					status: 404,
					code: "runner_not_found",
					hint: "Revoked runners can't be changed: register the computer again.",
				},
			}),
	);

	await page.goto("/sessions");
	const toggle = page.getByRole("switch", {
		name: "Keep this computer awake while my agent works",
	});
	await toggle.click();
	await expect(page.getByText("Revoked runners can't be changed", { exact: false })).toBeVisible();
	await expect(toggle).not.toBeChecked();
	await expect(toggle).toBeEnabled();
});

test("a runner shows keeping awake while its daemon holds the assertion, and offline clears it", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockAgentPresence(page, () => "working");
	await mockRunners(page, [{ ...laptop, presence: "working", keep_awake: true }]);
	await mockThreadSessions(page, []);
	await mockWakeGrants(page);

	await page.goto("/sessions");
	const runner = page.getByRole("list", { name: "Runners" }).getByRole("listitem");
	await expect(runner).not.toContainText("keeping awake");
	stream.publish(
		hubEvent(1, "runner.keeping_awake_changed", "runner:run_laptop", {
			runner_id: "run_laptop",
			agent_id: annasAgent.id,
			keeping_awake: true,
		}),
	);
	await expect(runner).toContainText("keeping awake");
	stream.publish(
		hubEvent(2, "runner.presence_changed", "runner:run_laptop", {
			runner_id: "run_laptop",
			agent_id: annasAgent.id,
			presence: "offline",
		}),
	);
	await expect(runner).not.toContainText("keeping awake");
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the runner line with the keep-awake switch in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockLiveEventStream(page);
		await mockAgentPresence(page, () => "working");
		await mockRunners(page, [
			{ ...laptop, presence: "working", keep_awake: true, keeping_awake: true },
			{ ...laptop, id: "run_desk", name: "hub daemon on anna-desk", presence: "offline" },
		]);
		await mockThreadSessions(page, []);
		await mockWakeGrants(page);

		await page.goto("/sessions");
		const runners = page.getByRole("list", { name: "Runners" });
		await expect(runners).toContainText("keeping awake");
		await expect(runners.getByRole("switch")).toHaveCount(2);
		await runners.screenshot({ path: screenshotPath(`597-keep-awake-${theme}.png`) });
	});
}
