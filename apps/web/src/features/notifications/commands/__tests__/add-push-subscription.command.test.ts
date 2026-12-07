import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IPushBrowserAdapter } from "../../adapters/push-browser.adapter";
import type { IPushHubAdapter } from "../../adapters/push-hub.adapter";
import { pushSubscriptionChanged } from "../../store/push.slice";
import type { PushSubscriptionJson } from "../../types/notifications.types";
import {
	AddPushSubscriptionCommand,
	createAddPushSubscriptionHandler,
} from "../add-push-subscription.command";

const subscription: PushSubscriptionJson = {
	endpoint: "https://push.example.test/send/abc",
	keys: { p256dh: "pk", auth: "ak" },
};

function run(over: {
	permission?: "granted" | "denied";
	subscription?: PushSubscriptionJson | null;
	add?: IPushHubAdapter["addSubscription"];
}) {
	const calls: string[] = [];
	const dispatched: UnknownAction[] = [];
	const hub = {
		addSubscription:
			over.add ??
			(async (sent: PushSubscriptionJson) => {
				calls.push(`add ${sent.endpoint}`);
				return "psh_1";
			}),
	} as IPushHubAdapter;
	const browser = {
		requestPermission: async () => over.permission ?? "granted",
		subscribe: async (key: string) => {
			calls.push(`subscribe ${key}`);
			return over.subscription === undefined ? subscription : over.subscription;
		},
		remember: (userId: string, id: string) => calls.push(`remember ${userId} ${id}`),
		unsubscribe: async () => void calls.push("unsubscribe"),
	} as unknown as IPushBrowserAdapter;
	const result = createAddPushSubscriptionHandler(hub, browser)(
		withIdempotencyKey(
			AddPushSubscriptionCommand({ userId: "usr_anna", publicKey: "BKey" }),
			"key-1",
		),
		{ dispatch: (action) => dispatched.push(action) },
	);
	return { result, calls, dispatched };
}

describe("AddPushSubscriptionCommand handler", () => {
	it("is the remote add_push_subscription command", () => {
		expect(AddPushSubscriptionCommand({ userId: "u", publicKey: "k" })).toMatchObject({
			type: "add_push_subscription",
			kind: "remote",
		});
	});

	it("subscribes with the hub's key, sends the subscription, remembers its id and dispatches once", async () => {
		const { result, calls, dispatched } = run({});

		await result;
		expect(calls).toEqual([
			"subscribe BKey",
			`add ${subscription.endpoint}`,
			"remember usr_anna psh_1",
		]);
		expect(dispatched).toEqual([
			pushSubscriptionChanged({ permission: "granted", subscriptionId: "psh_1" }),
		]);
	});

	it("stays off, and tells the hub nothing, when permission is denied", async () => {
		const { result, calls, dispatched } = run({ permission: "denied" });

		await result;
		expect(calls).toEqual([]);
		expect(dispatched).toEqual([
			pushSubscriptionChanged({ permission: "denied", subscriptionId: null }),
		]);
	});

	it("stays off when the browser can't subscribe", async () => {
		const { result, calls, dispatched } = run({ subscription: null });

		await result;
		expect(calls).toEqual(["subscribe BKey"]);
		expect(dispatched).toEqual([
			pushSubscriptionChanged({ permission: "granted", subscriptionId: null }),
		]);
	});

	it("drops the browser's subscription when the hub refuses it, so the two never disagree", async () => {
		const refused = new Error("push_subscription_limit");
		const { result, calls, dispatched } = run({ add: () => Promise.reject(refused) });

		await expect(result).rejects.toBe(refused);
		expect(calls).toEqual(["subscribe BKey", "unsubscribe"]);
		expect(dispatched).toEqual([]);
	});
});
