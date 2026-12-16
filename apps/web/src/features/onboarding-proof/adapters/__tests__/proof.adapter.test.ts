import { describe, expect, it } from "vitest";
import { toOnboardingProof } from "../proof.adapter";

type ApiProof = Parameters<typeof toOnboardingProof>[0];

const runner = { id: "run_01", name: "adam-laptop" };
const working: ApiProof = {
	machine: {
		done: true,
		install_command: "curl -fsSL https://hub.acme.test/install | sh",
		cli_signed_in: true,
		runner_registered: true,
	},
	agent: {
		done: false,
		runner,
		presence: "online",
		last_seen_at: "2026-12-16T10:29:00Z",
		harness: "pi",
		checks: [
			{ key: "versions", ok: true, detail: null, fix: null },
			{ key: "skill", ok: false, detail: "out of date", fix: "hub skill install" },
		],
	},
	test: {
		done: false,
		stage: "working",
		suggested_body: "Hi!",
		runner,
		answered_in_seconds: null,
	},
};

describe("toOnboardingProof", () => {
	it("maps the API's snake_case read model, runner and checks included", () => {
		expect(toOnboardingProof(working)).toEqual({
			machine: {
				done: true,
				installCommand: "curl -fsSL https://hub.acme.test/install | sh",
				cliSignedIn: true,
				runnerRegistered: true,
			},
			agent: {
				done: false,
				runner,
				presence: "online",
				lastSeenAt: "2026-12-16T10:29:00Z",
				harness: "pi",
				checks: [
					{ key: "versions", ok: true, detail: null, fix: null },
					{ key: "skill", ok: false, detail: "out of date", fix: "hub skill install" },
				],
			},
			test: {
				done: false,
				stage: "working",
				stall: null,
				suggestedBody: "Hi!",
				runner,
				answeredInSeconds: null,
			},
			allSet: null,
		});
	});

	it("turns what the hub leaves out into null, and maps a stall and All set", () => {
		const { runner: _agentRunner, ...agent } = working.agent;
		const { runner: _testRunner, ...test } = working.test;
		const proof = toOnboardingProof({
			...working,
			machine: { ...working.machine, install_command: null },
			agent: { ...agent, presence: "never_seen", last_seen_at: null },
			test: {
				...test,
				done: true,
				stage: "answered",
				answered_in_seconds: 4,
				stall: { reason: "usage_limit", stage: "working", error: null, ask_id: "ask_01" },
			},
			all_set: { hub_version: "0.4.36", runner_name: "adam-laptop", harness: null },
		});
		expect(proof.machine.installCommand).toBeNull();
		expect(proof.agent).toMatchObject({ runner: null, presence: "never_seen", lastSeenAt: null });
		expect(proof.test).toMatchObject({
			runner: null,
			answeredInSeconds: 4,
			stall: { reason: "usage_limit", stage: "working", error: null, askId: "ask_01" },
		});
		expect(proof.allSet).toEqual({
			hubVersion: "0.4.36",
			runnerName: "adam-laptop",
			harness: null,
		});
	});
});
