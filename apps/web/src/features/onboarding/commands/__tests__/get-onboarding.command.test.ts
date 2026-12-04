import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { onboardingLoaded } from "../../store/onboarding.slice";
import type { Onboarding } from "../../types/onboarding.types";
import { createGetOnboardingHandler, GetOnboardingCommand } from "../get-onboarding.command";

const onboarding: Onboarding = {
	hubUrl: "https://hub.acme.test",
	clientVersion: "0.3.5",
	dismissed: false,
	done: false,
	visible: true,
	items: [{ key: "signed_in", required: true, done: true, commands: [] }],
};

describe("GetOnboardingCommand handler", () => {
	it("is the remote get_onboarding command", () => {
		expect(GetOnboardingCommand()).toMatchObject({ type: "get_onboarding", kind: "remote" });
	});

	it("reads the checklist and dispatches it once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createGetOnboardingHandler({
			getOnboarding: async () => onboarding,
			dismissOnboarding: () => Promise.reject(new Error("unused")),
		});
		const result = await handler(GetOnboardingCommand(), { dispatch: (a) => dispatched.push(a) });
		expect(result).toEqual(onboarding);
		expect(dispatched).toEqual([onboardingLoaded(onboarding)]);
	});
});
