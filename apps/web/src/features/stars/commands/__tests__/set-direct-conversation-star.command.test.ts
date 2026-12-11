import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IStarsAdapter } from "../../adapters/stars.adapter";
import { starSet } from "../../store/stars.slice";
import {
	createSetDirectConversationStarHandler,
	SetDirectConversationStarCommand,
} from "../set-direct-conversation-star.command";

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

describe("SetDirectConversationStarCommand", () => {
	it("is the remote set_direct_conversation_star command", () => {
		expect(SetDirectConversationStarCommand({ spaceId: "spc_1", starred: true })).toMatchObject({
			type: "set_direct_conversation_star",
			kind: "remote",
		});
	});

	it("shows the star once, then calls the hub, taking a star off too", async () => {
		const { adapter, calls, dispatched, context } = fake();
		await createSetDirectConversationStarHandler(adapter)(
			withIdempotencyKey(
				SetDirectConversationStarCommand({ spaceId: "spc_dm_1", starred: false }),
				"k2",
			),
			context,
		);

		expect(dispatched).toEqual([starSet({ spaceId: "spc_dm_1", starred: false })]);
		expect(calls).toEqual(["direct:spc_dm_1:false:k2"]);
	});
});
