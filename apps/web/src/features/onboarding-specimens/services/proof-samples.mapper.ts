import type {
	AgentProof,
	OnboardingProof,
	ProofCheck,
	ProofRunner,
	TestProof,
} from "@/features/onboarding-proof";

// Sample read models for the workshop: what the hub sends for a person at each point of the setup. Names are neutral
// (Adam's laptop, acme).

/** The points of the setup the workshop draws. */
export type ProofScenario = "fresh" | "broken" | "offline" | "ready" | "done";

export const sampleRunner: ProofRunner = { id: "run_01sample", name: "adam-laptop" };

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
export function sampleProof(scenario: ProofScenario, now: number): OnboardingProof {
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
