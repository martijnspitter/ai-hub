import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import {
	createDismissOnboardingHandler,
	DismissOnboardingCommand,
} from "../dismiss-onboarding.command";

describe("DismissOnboardingCommand handler", () => {
	it("is the remote dismiss_onboarding command", () => {
		expect(withIdempotencyKey(DismissOnboardingCommand(), "k")).toMatchObject({
			type: "dismiss_onboarding",
			kind: "remote",
		});
	});

	it("dismisses with the command's key and dispatches nothing: the event stream changes the checklist", async () => {
		const dispatched: UnknownAction[] = [];
		const keys: string[] = [];
		const handler = createDismissOnboardingHandler({
			getOnboarding: () => Promise.reject(new Error("unused")),
			dismissOnboarding: async (key) => {
				keys.push(key);
			},
		});
		await handler(withIdempotencyKey(DismissOnboardingCommand(), "k1"), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(keys).toEqual(["k1"]);
		expect(dispatched).toEqual([]);
	});
});
