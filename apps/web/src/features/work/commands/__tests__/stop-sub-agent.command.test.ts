import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import { createStopSubAgentHandler, StopSubAgentCommand } from "../stop-sub-agent.command";

describe("StopSubAgentCommand handler", () => {
	it("is the remote stop_swarm command", () => {
		expect(StopSubAgentCommand({ swarmId: "swm_1", number: 2 })).toMatchObject({
			type: "stop_swarm",
			kind: "remote",
		});
	});

	it("stops the sub-agent with the command's idempotency key and predicts nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const stopped: [string, number, string][] = [];
		const handler = createStopSubAgentHandler({
			getWorkStatus: async () => {
				throw new Error("not used");
			},
			stopThreadSession: async () => {
				throw new Error("not used");
			},
			stopSubAgent: async (swarmId, number, key) => {
				stopped.push([swarmId, number, key]);
			},
		});
		await handler(
			withIdempotencyKey(StopSubAgentCommand({ swarmId: "swm_1", number: 2 }), "key-1"),
			{
				dispatch: (a) => dispatched.push(a),
			},
		);
		expect(stopped).toEqual([["swm_1", 2, "key-1"]]);
		expect(dispatched).toEqual([]);
	});
});
