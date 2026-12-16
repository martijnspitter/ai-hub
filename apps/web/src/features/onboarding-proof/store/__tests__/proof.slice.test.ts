import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OnboardingProof } from "../../types/proof.types";
import {
	onboardingProofLoaded,
	onboardingProofReducer,
	selectOnboardingProof,
	selectProofChanges,
	selectProofMe,
	selectTestMessageDraft,
	testMessageChanged,
} from "../proof.slice";

const proof: OnboardingProof = {
	machine: {
		done: true,
		installCommand: "curl -fsSL https://hub.acme.test/install | sh",
		cliSignedIn: true,
		runnerRegistered: true,
	},
	agent: {
		done: true,
		runner: { id: "run_01", name: "adam-laptop" },
		presence: "online",
		lastSeenAt: "2026-12-16T10:29:40Z",
		harness: "pi",
		checks: [],
	},
	test: {
		done: false,
		stage: "not_started",
		stall: null,
		suggestedBody: "Hi!",
		runner: null,
		answeredInSeconds: null,
	},
	allSet: null,
};
const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function event(type: string): HubEvent {
	return {
		seq: 1,
		id: "evt_1",
		type,
		occurred_at: "2026-12-01T10:00:00Z",
		actor: anna,
		subject: "x:1",
		payload: {},
	};
}

const root = (onboardingProof: ReturnType<typeof onboardingProofReducer>) => ({ onboardingProof });

describe("onboardingProof slice", () => {
	it("keeps the proof the hub last said, and the newest read wins", () => {
		const first = onboardingProofReducer(undefined, onboardingProofLoaded(proof));
		expect(selectOnboardingProof(root(first))).toEqual(proof);
		const fresh: OnboardingProof = { ...proof, machine: { ...proof.machine, done: false } };
		const next = onboardingProofReducer(first, onboardingProofLoaded(fresh));
		expect(selectOnboardingProof(root(next))).toEqual(fresh);
	});

	it("keeps what was typed per view scope, and drops it when the view ends", () => {
		const typed = onboardingProofReducer(undefined, testMessageChanged({ scope: "a", body: "Hi" }));
		expect(selectTestMessageDraft(root(typed), "a")).toBe("Hi");
		expect(selectTestMessageDraft(root(typed), "b")).toBeNull();
		const ended = onboardingProofReducer(typed, viewScopeEnded("a"));
		expect(selectTestMessageDraft(root(ended), "a")).toBeNull();
	});

	it("counts the events that can change the proof, and only those", () => {
		let s = onboardingProofReducer(undefined, { type: "@@init" });
		for (const type of [
			"runner.presence_changed",
			"runner.inventory_reported",
			"thread_session.started",
			"thread_session.held",
			"thread_session.released",
			"thread.agent_activity_changed",
			"message.posted",
			"ask.created",
			"runner.registered",
			"runner.revoked",
		]) {
			s = onboardingProofReducer(s, eventsReceived([event(type)]));
		}
		expect(selectProofChanges(root(s))).toBe(10);
		s = onboardingProofReducer(
			s,
			eventsReceived([event("swarm.started"), event("inbox.item_created")]),
		);
		expect(selectProofChanges(root(s))).toBe(10);
	});

	it("knows you and your agent from the bootstrap", () => {
		const me = {
			user: { id: "usr_anna", handle: "anna", display_name: "Anna" },
			agent: { id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" },
			acting_as: anna,
		};
		const s = onboardingProofReducer(
			undefined,
			bootstrapReceived({ me } as unknown as Parameters<typeof bootstrapReceived>[0]),
		);
		expect(selectProofMe(root(s))).toEqual({ actor: anna, agentHandle: "anna/agent" });
	});

	it("resets on sign-out", () => {
		const loaded = onboardingProofReducer(undefined, onboardingProofLoaded(proof));
		const out = onboardingProofReducer(loaded, signedOut());
		expect(selectOnboardingProof(root(out))).toBeNull();
		expect(selectProofChanges(root(out))).toBe(0);
	});
});
