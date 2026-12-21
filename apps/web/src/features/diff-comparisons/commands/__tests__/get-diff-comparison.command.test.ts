import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IDiffComparisonsAdapter } from "../../adapters/diff-comparisons.adapter";
import {
	createGetDiffComparisonHandler,
	GetDiffComparisonCommand,
} from "../get-diff-comparison.command";

const payload = {
	threadId: "msg_1",
	threadPath: "/channels/dev/threads/msg_1",
	to: "art_2",
	from: "art_1",
	surface: "panel",
	mode: undefined,
} as const;

describe("get_diff_comparison (#849)", () => {
	it("is a remote command", () => {
		expect(GetDiffComparisonCommand(payload)).toMatchObject({
			type: "get_diff_comparison",
			kind: "remote",
		});
	});

	it("asks the hub once and resolves to the comparison's id, dispatching nothing: the diff view reads it itself", async () => {
		const calls: string[] = [];
		const adapter: IDiffComparisonsAdapter = {
			getComparison: async (to, from, key) => {
				calls.push(`${to} ${from} ${key}`);
				return "art_cmp";
			},
		};
		const dispatched: UnknownAction[] = [];
		const id = await createGetDiffComparisonHandler(adapter)(
			withIdempotencyKey(GetDiffComparisonCommand(payload), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(id).toBe("art_cmp");
		expect(calls).toEqual(["art_2 art_1 k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
