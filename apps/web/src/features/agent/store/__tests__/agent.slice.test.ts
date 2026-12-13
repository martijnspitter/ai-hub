import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import type { AgentSession, Runner, WakeGrant } from "../../types/agent.types";
import {
	agentPresenceReceived,
	agentReducer,
	runnersLoaded,
	selectPresence,
	selectRunners,
	selectSessions,
	selectWakeGrants,
	selectWakeGrantsStale,
	threadSessionsLoaded,
	wakeGrantsLoaded,
} from "../agent.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const bootstrap: HubBootstrap = {
	me: {
		user: { ...anna, email: "anna@acme.test", role: "admin", created_at: "2026-12-01T10:00:00Z" },
		agent: {
			id: "agt_anna",
			kind: "personal",
			handle: "anna/agent",
			display_name: "Anna's agent",
			created_at: "2026-12-01T10:00:00Z",
		},
		acting_as: anna,
	},
	channels: [],
	seq: 0,
	inbox_pending: 0,
	connected_services: [],
};

let seq = 0;
function event(type: string, payload: HubEvent["payload"], at = "2026-12-01T10:05:00Z"): HubEvent {
	seq++;
	return { seq, id: `evt_${seq}`, type, occurred_at: at, actor: anna, subject: "runner", payload };
}

const laptop: Runner = {
	id: "run_laptop",
	name: "laptop",
	presence: "offline",
	presenceChangedAt: "2026-12-01T10:00:00Z",
	harnesses: [],
	repos: [],
	canServe: [],
	managedClonesBytes: 0,
	isolation: { name: "none", version: "" },
	keepAwake: false,
	keepingAwake: false,
	canOpenViews: [],
};
const session: AgentSession = {
	id: "ses_1",
	agentId: "agt_me",
	runnerId: "run_1",
	threadId: "msg_1",
	harness: "claude-code",
	mode: "talk",
	state: "idle",
	holder: null,
	heldUntil: null,
	repo: null,
	note: null,
	actedBeforeSaying: null,
	createdAt: "2026-12-01T10:00:00Z",
	updatedAt: "2026-12-01T10:01:00Z",
};

function given(...actions: Parameters<typeof agentReducer>[1][]) {
	const state = actions.reduce(agentReducer, agentReducer(undefined, bootstrapReceived(bootstrap)));
	return { agent: state };
}

describe("agent slice", () => {
	it("marks an agent's presence stale when one of its runners changes, so it is read again", () => {
		const state = given(
			agentPresenceReceived({ agentId: "agt_bob", presence: "idle", since: null }),
			eventsReceived([
				event("runner.presence_changed", {
					runner_id: "run_bob",
					agent_id: "agt_bob",
					presence: "offline",
				}),
			]),
		);
		expect(selectPresence(state, "agt_bob")).toEqual({
			presence: "idle",
			since: null,
			stale: true,
		});
		const reread = given(
			agentPresenceReceived({ agentId: "agt_bob", presence: "idle", since: null }),
			agentPresenceReceived({
				agentId: "agt_bob",
				presence: "offline",
				since: "2026-12-01T10:05:00Z",
			}),
		);
		expect(selectPresence(reread, "agt_bob")?.stale).toBe(false);
	});

	it("projects your agent's runners: registered, inventory, presence, revoked", () => {
		const state = given(
			runnersLoaded([laptop]),
			eventsReceived([
				event("runner.registered", {
					runner_id: "run_desk",
					agent_id: "agt_anna",
					name: "desktop",
				}),
				event("runner.registered", { runner_id: "run_bob", agent_id: "agt_bob", name: "bob's" }),
				event("runner.inventory_reported", {
					runner_id: "run_laptop",
					agent_id: "agt_anna",
					harnesses: ["pi"],
					repos: ["github.com/acme/web-app"],
					isolation: "nono",
					isolation_version: "0.83.0",
					can_serve: ["github.com/acme/web-app", "github.com/acme/api"],
					managed_clones_bytes: 482344960,
				}),
				event("runner.presence_changed", {
					runner_id: "run_laptop",
					agent_id: "agt_anna",
					presence: "working",
				}),
				event("runner.revoked", { runner_id: "run_desk", agent_id: "agt_anna" }),
			]),
		);
		expect(selectRunners(state)).toEqual({
			run_laptop: {
				...laptop,
				presence: "working",
				presenceChangedAt: "2026-12-01T10:05:00Z",
				harnesses: ["pi"],
				repos: ["github.com/acme/web-app"],
				canServe: ["github.com/acme/web-app", "github.com/acme/api"],
				managedClonesBytes: 482344960,
				isolation: { name: "nono", version: "0.83.0" },
			},
		});
	});

	it("projects keep_awake_set and keeping_awake_changed, and going offline clears keeping awake", () => {
		const on = [
			runnersLoaded([{ ...laptop, presence: "working" }]),
			eventsReceived([
				event("runner.keep_awake_set", {
					runner_id: "run_laptop",
					agent_id: "agt_anna",
					keep_awake: true,
				}),
				event("runner.keeping_awake_changed", {
					runner_id: "run_laptop",
					agent_id: "agt_anna",
					keeping_awake: true,
				}),
			]),
		];
		expect(selectRunners(given(...on))?.run_laptop).toMatchObject({
			keepAwake: true,
			keepingAwake: true,
		});
		const offline = given(
			...on,
			eventsReceived([
				event("runner.presence_changed", {
					runner_id: "run_laptop",
					agent_id: "agt_anna",
					presence: "offline",
				}),
			]),
		);
		expect(selectRunners(offline)?.run_laptop).toMatchObject({
			keepAwake: true,
			keepingAwake: false,
			canOpenViews: [],
		});
		const released = given(
			...on,
			eventsReceived([
				event("runner.keeping_awake_changed", {
					runner_id: "run_laptop",
					agent_id: "agt_anna",
					keeping_awake: false,
				}),
			]),
		);
		expect(selectRunners(released)?.run_laptop?.keepingAwake).toBe(false);
	});

	it("a registered runner starts with keep-awake off", () => {
		const state = given(
			runnersLoaded([]),
			eventsReceived([
				event("runner.registered", {
					runner_id: "run_desk",
					agent_id: "agt_anna",
					name: "desktop",
				}),
			]),
		);
		expect(selectRunners(state)?.run_desk).toMatchObject({ keepAwake: false, keepingAwake: false });
	});

	it("keeps a newer runner state than an older snapshot", () => {
		const state = given(
			runnersLoaded([laptop]),
			eventsReceived([
				event("runner.presence_changed", {
					runner_id: "run_laptop",
					agent_id: "agt_anna",
					presence: "idle",
				}),
			]),
			runnersLoaded([laptop]),
		);
		expect(selectRunners(state)?.run_laptop?.presence).toBe("idle");
	});

	it("projects your agent's thread sessions: started, held, released", () => {
		const state = given(
			threadSessionsLoaded([session]),
			eventsReceived([
				event("thread_session.started", {
					session_id: "ses_2",
					agent_id: "agt_anna",
					thread_id: "msg_2",
					harness: "pi",
					resume_id: "r2",
					mode: "talk",
					holder: "hub-daemon@laptop/1",
					held_until: "2026-12-01T10:07:00Z",
					repo: "github.com/acme/web-app",
				}),
				event("thread_session.held", {
					session_id: "ses_2",
					agent_id: "agt_anna",
					holder: "hub-daemon@laptop/1",
					held_until: "2026-12-01T10:08:00Z",
					state: "working",
				}),
				event("thread_session.released", {
					session_id: "ses_1",
					agent_id: "agt_anna",
					state: "ended",
				}),
			]),
		);
		const sessions = selectSessions(state);
		expect(sessions?.ses_2).toMatchObject({
			state: "working",
			heldUntil: "2026-12-01T10:08:00Z",
			threadId: "msg_2",
			repo: "github.com/acme/web-app",
		});
		expect(sessions?.ses_1).toMatchObject({
			state: "ended",
			holder: null,
			updatedAt: "2026-12-01T10:05:00Z",
		});
	});

	it("shows a held session's note until the next hold or its release clears it", () => {
		const held = (note?: string) =>
			event("thread_session.held", {
				session_id: "ses_1",
				agent_id: "agt_anna",
				holder: "hub-daemon@laptop/1",
				held_until: "2026-12-01T10:08:00Z",
				state: "waiting",
				...(note ? { note } : {}),
			});
		const note = "Waiting: denied these commands:\n- Bash: make test";
		const noteAfter = (...events: HubEvent[]) =>
			selectSessions(given(threadSessionsLoaded([session]), eventsReceived(events)))?.ses_1?.note;
		expect(noteAfter(held(note))).toBe(note);
		expect(noteAfter(held(note), held())).toBeNull();
		expect(
			noteAfter(
				held(note),
				event("thread_session.released", {
					session_id: "ses_1",
					agent_id: "agt_anna",
					state: "idle",
				}),
			),
		).toBeNull();
	});

	it("counts a turn that acted before saying what it would do, and keeps the last tool (#608)", () => {
		const acted = (tool: string) =>
			event("thread_session.acted_before_saying", {
				session_id: "ses_1",
				agent_id: "agt_anna",
				thread_id: "msg_1",
				tool,
			});
		const sessionAfter = (...events: HubEvent[]) =>
			selectSessions(given(threadSessionsLoaded([session]), eventsReceived(events)))?.ses_1;
		expect(sessionAfter()?.actedBeforeSaying).toBeNull();
		expect(sessionAfter(acted("Edit"))?.actedBeforeSaying).toEqual({ turns: 1, tool: "Edit" });
		expect(sessionAfter(acted("Edit"), acted("Bash"))?.actedBeforeSaying).toEqual({
			turns: 2,
			tool: "Bash",
		});
		// A hold or release keeps the count.
		expect(
			sessionAfter(
				acted("Edit"),
				event("thread_session.released", {
					session_id: "ses_1",
					agent_id: "agt_anna",
					state: "idle",
				}),
			)?.actedBeforeSaying?.turns,
		).toBe(1);
	});

	it("resets on sign-out", () => {
		const state = agentReducer(given(runnersLoaded([laptop])).agent, signedOut());
		expect(state).toEqual({
			myAgentId: null,
			presence: {},
			runners: null,
			sessions: null,
			grants: null,
			grantsStale: false,
		});
	});

	const grant: WakeGrant = {
		id: "wgr_1",
		threadId: "msg_1",
		sender: { id: "usr_bob", handle: "bob", displayName: "Bob" },
		createdAt: "2026-12-01T10:00:00Z",
		expiresAt: "2026-12-02T10:00:00Z",
	};

	it("drops a revoked grant (#156)", () => {
		const state = given(
			wakeGrantsLoaded([grant]),
			eventsReceived([event("wake.grant_revoked", { grant_id: "wgr_1", agent_id: "agt_anna" })]),
		);
		expect(selectWakeGrants(state)).toEqual({});
	});

	it("marks the grants stale when your agent gets a new one, so they are read again", () => {
		const created = (agentId: string) =>
			event("wake.grant_created", { grant_id: "wgr_2", agent_id: agentId, sender_id: "usr_carol" });
		expect(selectWakeGrantsStale(given(eventsReceived([created("agt_anna")])))).toBe(false); // not listed yet
		const state = given(wakeGrantsLoaded([grant]), eventsReceived([created("agt_anna")]));
		expect(selectWakeGrantsStale(state)).toBe(true);
		expect(
			selectWakeGrantsStale(given(wakeGrantsLoaded([grant]), eventsReceived([created("agt_bob")]))),
		).toBe(false);
		const reread = agentReducer(state.agent, wakeGrantsLoaded([grant]));
		expect(reread.grantsStale).toBe(false);
	});
});
