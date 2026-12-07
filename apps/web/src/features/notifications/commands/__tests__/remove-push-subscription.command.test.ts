import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IPushBrowserAdapter } from "../../adapters/push-browser.adapter";
import type { IPushHubAdapter } from "../../adapters/push-hub.adapter";
import { pushSubscriptionRemoved } from "../../store/push.slice";
import {
	createRemovePushSubscriptionHandler,
	RemovePushSubscriptionCommand,
} from "../remove-push-subscription.command";

function run(rememberedId: string | null, remove?: IPushHubAdapter["removeSubscription"]) {
	const calls: string[] = [];
	const dispatched: UnknownAction[] = [];
	const result = createRemovePushSubscriptionHandler(
		{
			removeSubscription: remove ?? (async (id: string) => void calls.push(`remove ${id}`)),
		} as IPushHubAdapter,
		{
			rememberedId: () => rememberedId,
			unsubscribe: async () => void calls.push("unsubscribe"),
		} as unknown as IPushBrowserAdapter,
	)(RemovePushSubscriptionCommand(), { dispatch: (action) => dispatched.push(action) });
	return { result, calls, dispatched };
}

describe("RemovePushSubscriptionCommand handler", () => {
	it("is the remote remove_push_subscription command", () => {
		expect(RemovePushSubscriptionCommand()).toMatchObject({
			type: "remove_push_subscription",
			kind: "remote",
		});
	});

	it("asks the hub to forget the subscription, then drops the browser's, and dispatches once", async () => {
		const { result, calls, dispatched } = run("psh_1");

		await result;
		expect(calls).toEqual(["remove psh_1", "unsubscribe"]);
		expect(dispatched).toEqual([pushSubscriptionRemoved()]);
	});

	it("only drops the browser's subscription when no id was kept", async () => {
		const { result, calls } = run(null);

		await result;
		expect(calls).toEqual(["unsubscribe"]);
	});

	it("keeps the browser's subscription when the hub can't be told, so Turn off can be tried again", async () => {
		const down = new Error("unreachable");
		const { result, calls, dispatched } = run("psh_1", () => Promise.reject(down));

		await expect(result).rejects.toBe(down);
		expect(calls).toEqual([]);
		expect(dispatched).toEqual([]);
	});
});
