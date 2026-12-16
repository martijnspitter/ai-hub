import { describe, expect, it } from "vitest";
import type {
	AgentProof,
	OnboardingProof,
	ProofCheck,
	ProofRunner,
	TestProof,
} from "../../types/proof.types";
import { agoOf, proofViewModel, sendStateOf, unreadyOf } from "../proof.mapper";

// What the hub sends for a person at each point of the setup. Names are neutral (Adam's laptop, acme).
type ProofScenario = "fresh" | "broken" | "offline" | "ready" | "done";

const sampleRunner: ProofRunner = { id: "run_01sample", name: "adam-laptop" };

const sampleHubUrl = "https://hub.acme.test";
const sampleInstallCommand = `curl -fsSL ${sampleHubUrl}/install | sh`;
const sampleBody =
	"Hi! This is my first message from the Get started checklist. Please say hello back so I know you hear me.";

/** The checks of a healthy machine. */
const passingChecks: ProofCheck[] = [
	{ key: "versions", ok: true, detail: "hub 0.4.0, the same as this hub", fix: null },
	{ key: "harness", ok: true, detail: "pi 0.9.1 found and starts", fix: null },
	{ key: "skill", ok: true, detail: "hub's instructions for pi are current", fix: null },
	{ key: "daemon", ok: true, detail: "running as a service", fix: null },
];

/** Checks with two failures, each with its fix. */
const failingChecks: ProofCheck[] = [
	{
		key: "versions",
		ok: false,
		detail: "hub 0.3.5 is older than this hub (0.4.0)",
		fix: "hub update",
	},
	passingChecks[1] as ProofCheck,
	{
		key: "skill",
		ok: false,
		detail: "hub's instructions for pi are out of date",
		fix: "hub skill install",
	},
	passingChecks[3] as ProofCheck,
];

const minute = 60_000;

/** An agent that is online with every check passing. */
function runningAgent(now: number): AgentProof {
	return {
		done: true,
		runner: sampleRunner,
		presence: "online",
		lastSeenAt: new Date(now - 20_000).toISOString(),
		harness: "pi",
		checks: passingChecks,
	};
}

/** Nothing registered yet. */
function unregisteredAgent(): AgentProof {
	return {
		done: false,
		runner: null,
		presence: "never_seen",
		lastSeenAt: null,
		harness: null,
		checks: [],
	};
}

const untestedTest: TestProof = {
	done: false,
	stage: "not_started",
	stall: null,
	suggestedBody: sampleBody,
	runner: null,
	answeredInSeconds: null,
};

/** The proof of a person at one point of the setup (`fresh` → `done`). */
function sampleProof(scenario: ProofScenario, now: number): OnboardingProof {
	const machine = {
		done: true,
		installCommand: sampleInstallCommand,
		cliSignedIn: true,
		runnerRegistered: true,
	};
	const allSet = { hubVersion: "0.4.0", runnerName: sampleRunner.name, harness: "pi" };
	switch (scenario) {
		case "fresh":
			return {
				machine: { ...machine, done: false, cliSignedIn: false, runnerRegistered: false },
				agent: unregisteredAgent(),
				test: untestedTest,
				allSet: null,
			};
		case "broken":
			return {
				machine,
				agent: { ...runningAgent(now), done: false, checks: failingChecks },
				test: untestedTest,
				allSet: null,
			};
		case "offline":
			return {
				machine,
				agent: {
					...runningAgent(now),
					done: false,
					presence: "offline",
					lastSeenAt: new Date(now - 14 * minute).toISOString(),
					checks: [
						...passingChecks.slice(0, 3),
						{
							key: "daemon",
							ok: false,
							detail: "the daemon isn't running",
							fix: "hub daemon start",
						},
					],
				},
				test: untestedTest,
				allSet: null,
			};
		case "ready":
			return { machine, agent: runningAgent(now), test: untestedTest, allSet: null };
		case "done":
			return {
				machine,
				agent: runningAgent(now),
				test: {
					...untestedTest,
					done: true,
					stage: "answered",
					runner: sampleRunner,
					answeredInSeconds: 4,
				},
				allSet,
			};
	}
}

const now = Date.UTC(2026, 11, 16, 10, 30);
const context = { now, draft: null, send: "idle" as const };

describe("agoOf", () => {
	const ago = (ms: number) => agoOf(new Date(now - ms).toISOString(), now);
	it("words how long ago", () => {
		expect(ago(20_000)).toBe("just now");
		expect(ago(2 * 60_000)).toBe("2 min ago");
		expect(ago(3 * 3_600_000)).toBe("3 h ago");
		expect(ago(2 * 86_400_000)).toBe("2 d ago");
		expect(ago(-5_000)).toBe("just now");
	});
});

describe("machine step", () => {
	it("to do: the one command and two ✗ facts", () => {
		const { machine } = proofViewModel(sampleProof("fresh", now), context);
		expect(machine).toMatchObject({
			state: "todo",
			status: "To do",
			command: "curl -fsSL https://hub.acme.test/install | sh",
		});
		expect(machine.facts.map((f) => [f.key, f.ok])).toEqual([
			["cli", false],
			["runner", false],
		]);
		expect(machine.facts[0]?.srLabel).toBe("hub is signed in as you: failing");
	});

	it("a hub that isn't a release build has no command, and says to build hub from source", () => {
		const fresh = sampleProof("fresh", now);
		const { machine } = proofViewModel(
			{ ...fresh, machine: { ...fresh.machine, installCommand: null } },
			context,
		);
		expect(machine).toMatchObject({ state: "todo", command: null, fromSource: true });
		expect(proofViewModel(fresh, context).machine.fromSource).toBe(false);
		const ready = sampleProof("ready", now);
		expect(
			proofViewModel({ ...ready, machine: { ...ready.machine, installCommand: null } }, context)
				.machine.fromSource,
		).toBe(false);
	});

	it("done: no command left, both facts ✓", () => {
		const { machine } = proofViewModel(sampleProof("ready", now), context);
		expect(machine).toMatchObject({ state: "done", status: "Done", command: null });
		expect(machine.facts.every((f) => f.ok)).toBe(true);
	});
});

describe("agent step", () => {
	it("is still to do while no runner registered, with nothing to check", () => {
		const { agent } = proofViewModel(sampleProof("fresh", now), context);
		expect(agent).toMatchObject({
			state: "todo",
			presence: "Not seen yet",
			presenceTone: "neutral",
			lastSeen: null,
			where: null,
			checks: [],
		});
	});

	it("is ✓ only online with every check passing", () => {
		const { agent } = proofViewModel(sampleProof("ready", now), context);
		expect(agent).toMatchObject({
			state: "done",
			presence: "Online",
			presenceTone: "success",
			lastSeen: "Last seen just now",
			where: "adam-laptop · pi",
		});
		expect(agent.checks.every((c) => c.ok && c.fix === null)).toBe(true);
	});

	it("is ✗ with the fix command of each failing check, and none for a passing one", () => {
		const { agent } = proofViewModel(sampleProof("broken", now), context);
		expect(agent).toMatchObject({ state: "problem", status: "Needs attention" });
		expect(agent.checks.map((c) => [c.key, c.ok, c.fix])).toEqual([
			["versions", false, "hub update"],
			["harness", true, null],
			["skill", false, "hub skill install"],
			["daemon", true, null],
		]);
		expect(agent.checks[0]?.label).toBe("hub and daemon versions match this hub");
	});

	it("shows again when a running agent goes offline", () => {
		const { agent } = proofViewModel(sampleProof("offline", now), context);
		expect(agent).toMatchObject({
			state: "problem",
			presence: "Offline",
			presenceTone: "danger",
			lastSeen: "Last seen 14 min ago",
		});
		expect(agent.checks.find((c) => c.key === "daemon")?.fix).toBe("hub daemon start");
	});

	it("shows a check it doesn't know as its key", () => {
		const proof = sampleProof("broken", now);
		const odd: OnboardingProof = {
			...proof,
			agent: { ...proof.agent, checks: [{ key: "gpu", ok: false, detail: null, fix: "buy one" }] },
		};
		expect(proofViewModel(odd, context).agent.checks[0]).toMatchObject({
			label: "gpu",
			fix: "buy one",
		});
	});
});

describe("test step", () => {
	const ready = sampleProof("ready", now);
	const at = (patch: Partial<OnboardingProof["test"]>): OnboardingProof => ({
		...ready,
		test: { ...ready.test, ...patch },
	});

	it("composes: the hub's words, editable, sendable", () => {
		const { test } = proofViewModel(ready, context);
		expect(test).toMatchObject({
			phase: "compose",
			state: "todo",
			stages: [],
			stall: null,
			canSend: true,
		});
		expect(test.draft).toMatch(/^Hi! This is my first message/);
		expect(proofViewModel(ready, { ...context, draft: "Hello" }).test.draft).toBe("Hello");
	});

	it("can't send an empty message, or while sending; says when sending failed", () => {
		expect(proofViewModel(ready, { ...context, draft: "  " }).test.canSend).toBe(false);
		const sending = proofViewModel(ready, { ...context, send: "pending" }).test;
		expect(sending).toMatchObject({ canSend: false, sending: true });
		expect(proofViewModel(ready, { ...context, send: "failed" }).test.sendFailed).toBe(true);
	});

	it("walks the four stages, and names the runner once it picked the message up", () => {
		const stages = (patch: Partial<OnboardingProof["test"]>) =>
			proofViewModel(at(patch), context).test.stages.map((s) => `${s.state}:${s.label}`);
		expect(stages({ stage: "waiting_for_machine" })).toEqual([
			"current:Waiting for your machine",
			"pending:Picked up by your machine",
			"pending:Your agent is working",
			"pending:Answered",
		]);
		expect(stages({ stage: "working", runner: sampleRunner })).toEqual([
			"done:Waiting for your machine",
			"done:Picked up by adam-laptop",
			"current:Your agent is working",
			"pending:Answered",
		]);
		expect(proofViewModel(at({ stage: "working" }), context).test.phase).toBe("running");
	});

	it("is done with the seconds it took", () => {
		const { test } = proofViewModel(sampleProof("done", now), context);
		expect(test).toMatchObject({ phase: "answered", state: "done" });
		expect(test.stages.map((s) => s.state)).toEqual(["done", "done", "done", "done"]);
		expect(test.stages[3]?.label).toBe("Answered in 4 s");
	});

	it("says why a stage stalls and what to do, for each reason", () => {
		const stalled = (
			stage: "waiting_for_machine" | "working",
			reason: "machine_offline" | "session_failed" | "usage_limit",
			error: string | null,
		) => proofViewModel(at({ stage, stall: { reason, stage, error, askId: null } }), context).test;

		const offline = stalled("waiting_for_machine", "machine_offline", null);
		expect(offline).toMatchObject({ state: "problem" });
		expect(offline.stall).toMatchObject({
			title: "Your machine is offline",
			command: "hub daemon status",
			link: null,
		});
		expect(offline.stages[0]?.state).toBe("stalled");

		const failed = stalled("working", "session_failed", "pi exited with status 1");
		expect(failed.stall).toMatchObject({
			title: "Your agent's session failed",
			body: "pi exited with status 1",
		});
		expect(failed.stages.map((s) => s.state)).toEqual(["done", "done", "stalled", "pending"]);
		expect(stalled("working", "session_failed", null).stall?.body).toBe(
			"The session stopped with an error.",
		);

		const limit = stalled("working", "usage_limit", null);
		expect(limit.stall).toMatchObject({
			title: "Your agent hit a usage limit",
			command: null,
			link: { href: "/inbox" },
		});
	});
});

describe("progress and All set", () => {
	it("counts the steps done", () => {
		expect(proofViewModel(sampleProof("fresh", now), context)).toMatchObject({
			done: 0,
			allSet: null,
		});
		expect(proofViewModel(sampleProof("ready", now), context)).toMatchObject({ done: 2 });
	});

	it("leaves out the harness when the runner reported none", () => {
		const done = sampleProof("done", now);
		const { allSet } = proofViewModel(
			{ ...done, allSet: done.allSet && { ...done.allSet, harness: null } },
			context,
		);
		expect(allSet?.facts.map((f) => f.key)).toEqual(["hub", "runner"]);
	});

	it("says what is running when everything is done", () => {
		const { allSet, done } = proofViewModel(sampleProof("done", now), context);
		expect(done).toBe(3);
		expect(allSet?.title).toBe("You're all set");
		expect(allSet?.summary).toBe("Your agent answers you from your own machine.");
		expect(allSet?.facts.map((f) => [f.label, f.value])).toEqual([
			["hub", "0.4.0"],
			["Runner", "adam-laptop"],
			["Harness", "pi"],
		]);
	});
});

describe("request states", () => {
	it("maps a request's status for the page", () => {
		expect(sendStateOf(null)).toBe("idle");
		expect(sendStateOf("pending")).toBe("pending");
		expect(sendStateOf("done")).toBe("idle");
		expect(sendStateOf("failed")).toBe("failed");
		expect(unreadyOf("loading", "ready")).toBe("loading");
		expect(unreadyOf("ready", "failed")).toBe("failed");
	});
});
