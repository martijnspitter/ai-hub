import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IStarsAdapter } from "../../adapters/stars.adapter";
import { starSet } from "../../store/stars.slice";
import { createSetChannelStarHandler, SetChannelStarCommand } from "../set-channel-star.command";

function fake() {
	const calls: string[] = [];
	const adapter: IStarsAdapter = {
		setChannelStar: async (id, starred, key) => void calls.push(`channel:${id}:${starred}:${key}`),
		setDirectConversationStar: async (id, starred, key) =>
			void calls.push(`direct:${id}:${starred}:${key}`),
	};
	const dispatched: UnknownAction[] = [];
	return {
		adapter,
		calls,
		dispatched,
		context: { dispatch: (a: UnknownAction) => void dispatched.push(a) },
	};
}

describe("SetChannelStarCommand", () => {
	it("is the remote set_channel_star command", () => {
		expect(SetChannelStarCommand({ spaceId: "spc_1", starred: true })).toMatchObject({
			type: "set_channel_star",
			kind: "remote",
		});
	});

	it("shows the star once, then calls the hub with the key", async () => {
		const { adapter, calls, dispatched, context } = fake();
		await createSetChannelStarHandler(adapter)(
			withIdempotencyKey(SetChannelStarCommand({ spaceId: "spc_dev", starred: true }), "k1"),
			context,
		);

		expect(dispatched).toEqual([starSet({ spaceId: "spc_dev", starred: true })]);
		expect(calls).toEqual(["channel:spc_dev:true:k1"]);
	});
});
