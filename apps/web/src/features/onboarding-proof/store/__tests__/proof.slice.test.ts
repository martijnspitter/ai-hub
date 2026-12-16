import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import { sampleProof } from "../../adapters/proof.samples";
import {
	onboardingProofLoaded,
	onboardingProofReducer,
	selectOnboardingProof,
	selectTestMessageDraft,
	testMessageChanged,
} from "../proof.slice";

const proof = sampleProof("ready", Date.UTC(2026, 11, 16, 10, 30));
const root = (onboardingProof: ReturnType<typeof onboardingProofReducer>) => ({ onboardingProof });

describe("onboardingProof slice", () => {
	it("keeps the proof the hub last said, and the newest read wins", () => {
		const first = onboardingProofReducer(undefined, onboardingProofLoaded(proof));
		expect(selectOnboardingProof(root(first))).toEqual(proof);
		const fresh = sampleProof("fresh", 0);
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

	it("resets on sign-out", () => {
		const loaded = onboardingProofReducer(undefined, onboardingProofLoaded(proof));
		expect(selectOnboardingProof(root(onboardingProofReducer(loaded, signedOut())))).toBeNull();
	});
});
