import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Onboarding } from "../../types/onboarding.types";
import {
	onboardingLoaded,
	onboardingReducer,
	selectOnboarding,
	selectOnboardingChanges,
} from "../onboarding.slice";

const onboarding: Onboarding = {
	hubUrl: "https://hub.acme.test",
	clientVersion: "0.3.5",
	dismissed: false,
	done: false,
	visible: true,
	items: [{ key: "signed_in", required: true, done: true, commands: [] }],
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

const init = onboardingReducer(undefined, { type: "@@init" });
const root = (onboarding: typeof init) => ({ onboarding });

describe("onboarding slice", () => {
	it("keeps the checklist as the hub last said it", () => {
		const s = onboardingReducer(init, onboardingLoaded(onboarding));
		expect(selectOnboarding(root(s))).toEqual(onboarding);
		const done = { ...onboarding, done: true, visible: false };
		expect(selectOnboarding(root(onboardingReducer(s, onboardingLoaded(done))))).toEqual(done);
	});

	it("counts the events that can tick an item, and only those", () => {
		let s = onboardingReducer(
			init,
			eventsReceived([event("runner.registered"), event("onboarding.dismissed")]),
		);
		expect(selectOnboardingChanges(root(s))).toBe(1);
		for (const type of [
			"user.joined",
			"message.posted",
			"agent.profile_updated",
			"space.member_joined",
			"direct_conversation.created",
		]) {
			s = onboardingReducer(s, eventsReceived([event(type)]));
		}
		expect(selectOnboardingChanges(root(s))).toBe(6);
		s = onboardingReducer(s, eventsReceived([event("swarm.started"), event("inbox.item_created")]));
		expect(selectOnboardingChanges(root(s))).toBe(6);
	});

	it("forgets everything when signed out", () => {
		const s = onboardingReducer(onboardingReducer(init, onboardingLoaded(onboarding)), signedOut());
		expect(selectOnboarding(root(s))).toBeNull();
		expect(selectOnboardingChanges(root(s))).toBe(0);
	});
});
