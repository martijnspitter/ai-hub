import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IThreadLifecycleAdapter } from "../../adapters/thread-lifecycle.adapter";
import { closeConfirmationAsked } from "../../store/close-confirmations.slice";
import type { OpenAsk } from "../../types/thread-lifecycle.types";
import { CloseThreadCommand, createCloseThreadHandler } from "../close-thread.command";

const unused = () => Promise.reject(new Error("not used"));
const open: OpenAsk[] = [{ askId: "ask_1", question: "Deploy to staging?" }];

async function run(asks: readonly OpenAsk[], payload: Parameters<typeof CloseThreadCommand>[0]) {
	const dispatched: UnknownAction[] = [];
	const calls: string[] = [];
	const adapter: IThreadLifecycleAdapter = {
		archiveThread: unused,
		closeThread: async (threadId, anyway, key) => {
			calls.push(`${threadId}:${anyway}:${key}`);
			return asks;
		},
	};
	await createCloseThreadHandler(adapter)(withIdempotencyKey(CloseThreadCommand(payload), "k1"), {
		dispatch: (action) => dispatched.push(action),
	});
	return { dispatched, calls };
}

describe("CloseThreadCommand handler", () => {
	it("is the remote close_thread command", () => {
		expect(CloseThreadCommand({ threadId: "msg_1" })).toMatchObject({
			type: "close_thread",
			kind: "remote",
		});
	});

	it("asks the hub to refuse while asks are open, and dispatches nothing when it went through", async () => {
		const { dispatched, calls } = await run([], { threadId: "msg_1" });
		expect(calls).toEqual(["msg_1:false:k1"]);
		expect(dispatched).toHaveLength(0);
	});

	it("dispatches the one confirmation when asks are open", async () => {
		const { dispatched } = await run(open, { threadId: "msg_1", origin: "command-centre" });
		expect(dispatched).toEqual([
			closeConfirmationAsked({
				threadId: "msg_1",
				intent: "close",
				asks: open,
				origin: "command-centre",
			}),
		]);
	});

	it("close anyway repeats the call with the asks cancelled", async () => {
		const { calls } = await run([], { threadId: "msg_1", anyway: true });
		expect(calls).toEqual(["msg_1:true:k1"]);
	});
});
