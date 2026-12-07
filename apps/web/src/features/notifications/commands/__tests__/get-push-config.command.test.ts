import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IPushBrowserAdapter } from "../../adapters/push-browser.adapter";
import type { IPushHubAdapter } from "../../adapters/push-hub.adapter";
import { pushStateRead } from "../../store/push.slice";
import { createGetPushConfigHandler, GetPushConfigCommand } from "../get-push-config.command";

describe("GetPushConfigCommand handler", () => {
	it("is the remote get_push_config command", () => {
		expect(GetPushConfigCommand({ userId: "usr_anna" })).toMatchObject({
			type: "get_push_config",
			kind: "remote",
		});
	});

	it("dispatches the hub's config and this browser's state for the person, exactly once", async () => {
		const asked: string[] = [];
		const dispatched: UnknownAction[] = [];

		await createGetPushConfigHandler(
			{ getConfig: async () => ({ enabled: true, publicKey: "BKey" }) } as IPushHubAdapter,
			{
				state: async (userId: string) => {
					asked.push(userId);
					return { supported: true, permission: "granted", subscriptionId: "psh_1" };
				},
			} as unknown as IPushBrowserAdapter,
		)(GetPushConfigCommand({ userId: "usr_anna" }), { dispatch: (a) => dispatched.push(a) });

		expect(asked).toEqual(["usr_anna"]);
		expect(dispatched).toEqual([
			pushStateRead({
				enabled: true,
				publicKey: "BKey",
				supported: true,
				permission: "granted",
				subscriptionId: "psh_1",
			}),
		]);
	});
});
