// The proof steps of Get started (#800) as the hub sends them, for a person at each point of the setup, and the events that
// move them. Typed from the generated spec like hub-mocks.ts.
import type { EventPayload, HubEvent } from "../src/core/types/hub-event.types";
import type { components } from "../src/shared/api/schema.gen";
import { annasAgent, freshProof, hubEvent } from "./hub-mocks";

type OnboardingProof = components["schemas"]["OnboardingProof"];
type OnboardingTestProof = components["schemas"]["OnboardingTestProof"];
type OnboardingCheck = components["schemas"]["OnboardingCheck"];

export const runner = { id: "run_adam", name: "adam-laptop" };

/** The checks of a healthy machine. */
export const passingChecks: OnboardingCheck[] = [
	{ key: "versions", ok: true, detail: null, fix: null },
	{ key: "skill", ok: true, detail: null, fix: null },
	{ key: "harness", ok: true, detail: null, fix: null },
	{ key: "daemon", ok: true, detail: null, fix: null },
];

const machineDone = {
	done: true,
	install_command: "curl -fsSL https://hub.acme.test/install | sh",
	cli_signed_in: true,
	runner_registered: true,
};

/** `at` ago, as the hub words a time: RFC 3339. */
const ago = (ms: number) => new Date(Date.now() - ms).toISOString();

/** The machine is set up and the agent is running, nothing sent yet. */
export const readyProof: OnboardingProof = {
	machine: machineDone,
	agent: {
		done: true,
		runner,
		presence: "online",
		last_seen_at: ago(20_000),
		harness: "pi",
		checks: passingChecks,
	},
	test: freshProof.test,
};

/** Two checks fail, each with its fix. */
export const brokenProof: OnboardingProof = {
	...readyProof,
	agent: {
		...readyProof.agent,
		done: false,
		checks: [
			{
				key: "versions",
				ok: false,
				detail: "Your daemon is version 0.3.5 and this hub is 0.4.0.",
				fix: "curl -fsSL https://hub.acme.test/install | sh",
			},
			{
				key: "skill",
				ok: false,
				detail: "The instructions hub gives your agent are missing or out of date on that machine.",
				fix: "hub skill install",
			},
			passingChecks[2] as OnboardingCheck,
			passingChecks[3] as OnboardingCheck,
		],
	},
};

/** The daemon stopped a while ago. */
export const offlineProof: OnboardingProof = {
	...readyProof,
	agent: {
		...readyProof.agent,
		done: false,
		presence: "offline",
		last_seen_at: ago(14 * 60_000),
	},
};

/** The test message at a stage; `readyProof` otherwise. */
export function testing(test: Partial<OnboardingTestProof>, base = readyProof): OnboardingProof {
	return { ...base, test: { ...base.test, ...test } };
}

/** The agent answered: all three steps are done. */
export const doneProof: OnboardingProof = {
	...testing({ done: true, stage: "answered", runner, answered_in_seconds: 4 }),
	all_set: { hub_version: "0.4.0", runner_name: runner.name, harness: "pi" },
};

// Events the hub sends while the proof moves: the page reads the proof again for each of them.

export const runnerPresenceChanged = (
	seq: number,
	presence: EventPayload<"runner.presence_changed">["presence"],
): HubEvent =>
	hubEvent(seq, "runner.presence_changed", `runner:${runner.id}`, {
		runner_id: runner.id,
		agent_id: annasAgent.id,
		presence,
	});

export const sessionStarted = (seq: number, threadId: string): HubEvent =>
	hubEvent(seq, "thread_session.started", `thread:${threadId}`, {
		session_id: "ses_1",
		agent_id: annasAgent.id,
		thread_id: threadId,
		harness: "pi",
		resume_id: "r1",
		mode: "talk",
		holder: "daemon-1",
		held_until: "2026-12-16T10:35:00Z",
		runner_id: runner.id,
	} satisfies EventPayload<"thread_session.started">);

export const sessionHeld = (seq: number, threadId: string): HubEvent =>
	hubEvent(seq, "thread_session.held", `thread:${threadId}`, {
		session_id: "ses_1",
		agent_id: annasAgent.id,
		holder: "daemon-1",
		held_until: "2026-12-16T10:35:00Z",
		state: "working",
	} satisfies EventPayload<"thread_session.held">);
