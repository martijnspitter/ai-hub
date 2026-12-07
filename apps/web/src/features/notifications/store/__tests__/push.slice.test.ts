import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import {
	pushReducer,
	pushStateRead,
	pushSubscriptionChanged,
	pushSubscriptionRemoved,
} from "../push.slice";

const read = pushStateRead({
	enabled: true,
	publicKey: "BKey",
	supported: true,
	permission: "default",
	subscriptionId: null,
});

describe("push slice", () => {
	it("holds nothing as loaded until the config is read", () => {
		expect(pushReducer(undefined, { type: "@@init" }).loaded).toBe(false);
		expect(pushReducer(undefined, read)).toMatchObject({
			loaded: true,
			enabled: true,
			publicKey: "BKey",
			supported: true,
		});
	});

	it("follows this browser subscribing and unsubscribing", () => {
		const on = pushReducer(
			pushReducer(undefined, read),
			pushSubscriptionChanged({ permission: "granted", subscriptionId: "psh_1" }),
		);
		expect(on).toMatchObject({ permission: "granted", subscriptionId: "psh_1" });

		expect(pushReducer(on, pushSubscriptionRemoved()).subscriptionId).toBeNull();
	});

	it("forgets everything on sign-out", () => {
		const state = pushReducer(pushReducer(undefined, read), signedOut());
		expect(state.loaded).toBe(false);
		expect(state.enabled).toBe(false);
	});
});
