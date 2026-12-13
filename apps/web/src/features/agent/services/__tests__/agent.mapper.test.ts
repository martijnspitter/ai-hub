import { describe, expect, it } from "vitest";
import type { AgentSession } from "../../types/agent.types";
import {
	actedSummaryViewModel,
	presenceViewModel,
	runnersViewModel,
	sessionsViewModel,
	toGrantsViewData,
	wakeGrantsViewModel,
} from "../agent.mapper";

describe("agent view models", () => {
	it("says an offline agent's messages are queued", () => {
		expect(presenceViewModel("offline", "2026-12-01T10:00:00Z")).toMatchObject({
			label: "offline · queued",
			tone: "neutral",
		});
		expect(presenceViewModel("working", "2026-12-01T10:00:00Z").label).toBe("working");
	});

	it("says an agent that never had a runner can't wake", () => {
		expect(presenceViewModel("offline", null)).toMatchObject({
			label: "offline · no runner",
			tone: "neutral",
		});
	});

	it("lists working runners first and shows their inventory", () => {
		const base = {
			presenceChangedAt: "2026-12-01T10:00:00Z",
			harnesses: [],
			repos: [],
			canServe: [],
			managedClonesBytes: 0,
			isolation: { name: "none" as const, version: "" },
			keepAwake: false,
			keepingAwake: false,
			canOpenViews: [],
		};
		const list = runnersViewModel([
			{ ...base, id: "a", name: "a", presence: "offline" },
			{ ...base, id: "b", name: "b", presence: "working", harnesses: ["pi", "claude-code"] },
		]);
		expect(list.map((r) => r.id)).toEqual(["b", "a"]);
		expect(list[0]?.harnesses).toBe("pi, claude-code");
		expect(list[1]?.harnesses).toBe("none reported");
		expect(list[1]?.isolation).toBe("no isolation");
		const nono = runnersViewModel([
			{
				...base,
				id: "c",
				name: "c",
				presence: "idle",
				isolation: { name: "nono", version: "0.83.0" },
			},
		]);
		expect(nono[0]?.isolation).toBe("nono 0.83.0");
	});

	it("shows who holds a session only while the hold lasts", () => {
		const s: AgentSession = {
			id: "ses_1",
			agentId: "agt_me",
			runnerId: "run_1",
			threadId: "msg_1",
			harness: "pi",
			mode: "talk",
			state: "working",
			holder: "hub-daemon@laptop/1",
			heldUntil: "2026-12-01T10:05:00Z",
			repo: "github.com/acme/web-app",
			note: null,
			actedBeforeSaying: null,
			createdAt: "2026-12-01T10:00:00Z",
			updatedAt: "2026-12-01T10:01:00Z",
		};
		const ended = { ...s, id: "ses_0", state: "ended" as const, updatedAt: "2026-12-01T11:00:00Z" };
		const before = sessionsViewModel([ended, s], Date.parse("2026-12-01T10:04:00Z"));
		expect(before.map((v) => v.id)).toEqual(["ses_1", "ses_0"]);
		expect(before[0]).toMatchObject({
			heldBy: "held by hub-daemon@laptop/1",
			harness: "pi · talk mode",
			repo: "acme/web-app",
			state: "working",
		});
		expect(
			sessionsViewModel([{ ...s, repo: null }], Date.parse("2026-12-01T10:04:00Z"))[0]?.repo,
		).toBeNull();
		expect(sessionsViewModel([s], Date.parse("2026-12-01T10:06:00Z"))[0]?.heldBy).toBeNull();
		expect(
			sessionsViewModel([{ ...s, mode: "work" }], Date.parse("2026-12-01T10:04:00Z"))[0]?.harness,
		).toBe("pi · work mode");
	});

	it("carries a session's note: why it waits", () => {
		const s: AgentSession = {
			id: "ses_1",
			agentId: "agt_me",
			runnerId: "run_1",
			threadId: "msg_1",
			harness: "claude-code",
			mode: "work",
			state: "waiting",
			holder: null,
			heldUntil: null,
			repo: null,
			note: "Waiting: denied these commands:\n- Bash: make test",
			actedBeforeSaying: null,
			createdAt: "2026-12-01T10:00:00Z",
			updatedAt: "2026-12-01T10:01:00Z",
		};
		expect(sessionsViewModel([s], 0)[0]?.note).toBe(s.note);
		expect(sessionsViewModel([{ ...s, note: null }], 0)[0]?.note).toBeNull();
	});

	it("lists the thread grants that still count, the soonest to expire first", () => {
		const bob = { id: "usr_bob", handle: "bob", displayName: "Bob" };
		const grant = { threadId: "msg_1", sender: bob, createdAt: "2026-12-01T10:00:00Z" };
		const list = wakeGrantsViewModel(
			[
				{ ...grant, id: "later", expiresAt: "2026-12-02T12:00:00Z" },
				{ ...grant, id: "sooner", expiresAt: "2026-12-02T10:00:00Z" },
				{ ...grant, id: "expired", expiresAt: "2026-12-01T09:00:00Z" },
			],
			Date.parse("2026-12-01T11:00:00Z"),
		);
		expect(list.map((g) => g.id)).toEqual(["sooner", "later"]);
		expect(list[0]).toMatchObject({ sender: "Bob (@bob)", thread: "Thread msg_1" });
		expect(list[0]?.expires).toMatch(/^expires /);
	});
});

describe("toGrantsViewData", () => {
	const now = Date.parse("2026-12-01T12:00:00Z");
	const bob = { id: "usr_bob", handle: "bob", displayName: "Bob" };
	const grant = (id: string, threadId: string, expiresAt: string) => ({
		id,
		threadId,
		sender: bob,
		createdAt: "2026-12-01T11:00:00Z",
		expiresAt,
	});
	const grants = [
		grant("wgr_late", "msg_b", "2026-12-02T10:00:00Z"),
		grant("wgr_soon", "msg_a", "2026-12-01T20:00:00Z"),
		grant("wgr_gone", "msg_c", "2026-12-01T11:30:00Z"),
	];

	it("lists the active grants, the soonest to expire first, titled by their thread", () => {
		const data = toGrantsViewData({ grants, titles: { msg_a: "Flaky sync" }, now, state: "ready" });
		expect(data.items.map((item) => [item.id, item.label])).toEqual([
			["wgr_soon", "Flaky sync"],
			["wgr_late", "Thread msg_b"],
		]);
		expect(data.items[0]?.hint).toContain("Bob (@bob)");
		expect(data.items[0]?.hint).toContain("granted");
	});

	it("↵ revokes at once and ⌘K opens the thread", () => {
		const [item] = toGrantsViewData({ grants, titles: {}, now, state: "ready" }).items;
		expect(item?.actions.primary).toEqual({
			actionId: "grant.revoke",
			data: { grantId: "wgr_soon" },
			label: "actions.grant.revoke",
		});
		expect(item?.actions.more?.[0]).toMatchObject({
			actionId: "nav.open",
			data: { path: "/threads/msg_a" },
		});
	});

	it("waits for the grants, and is empty without any", () => {
		expect(toGrantsViewData({ grants: null, titles: {}, now, state: "loading" }).state).toBe(
			"loading",
		);
		expect(toGrantsViewData({ grants: [], titles: {}, now, state: "ready" }).items).toEqual([]);
	});
});

describe("actedSummaryViewModel (#608)", () => {
	const s = (id: string, over: Partial<AgentSession> = {}): AgentSession => ({
		id,
		agentId: "agt_me",
		runnerId: null,
		threadId: "msg_1",
		harness: "pi",
		mode: "talk",
		state: "working",
		holder: null,
		heldUntil: null,
		repo: null,
		note: null,
		actedBeforeSaying: null,
		createdAt: "2026-12-01T10:00:00Z",
		updatedAt: "2026-12-01T10:01:00Z",
		...over,
	});

	it("counts open sessions with the note and their turns; ended sessions drop out", () => {
		const summary = actedSummaryViewModel([
			s("a", { actedBeforeSaying: { turns: 2, tool: "Edit" } }),
			s("b"),
			s("c", { state: "ended", actedBeforeSaying: { turns: 5, tool: "Bash" } }),
		]);
		expect(summary.any).toBe(true);
		expect(summary.text).toContain("1 of 2 open sessions");
		expect(summary.text).toContain("turns: 2");
	});

	it("says none did when none did", () => {
		const summary = actedSummaryViewModel([s("a")]);
		expect(summary.any).toBe(false);
		expect(summary.text).toContain("No open session acted");
	});
});
