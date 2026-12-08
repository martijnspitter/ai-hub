import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IThreadLifecycleAdapter } from "../../adapters/thread-lifecycle.adapter";
import { closeConfirmationAsked } from "../../store/close-confirmations.slice";
import type { OpenAsk } from "../../types/thread-lifecycle.types";
import { ArchiveThreadCommand, createArchiveThreadHandler } from "../archive-thread.command";

const unused = () => Promise.reject(new Error("not used"));
const open: OpenAsk[] = [{ askId: "ask_1", question: "Deploy to staging?" }];

async function run(asks: readonly OpenAsk[], payload: Parameters<typeof ArchiveThreadCommand>[0]) {
	const dispatched: UnknownAction[] = [];
	const calls: string[] = [];
	const adapter: IThreadLifecycleAdapter = {
		closeThread: unused,
		archiveThread: async (threadId, anyway, key) => {
			calls.push(`${threadId}:${anyway}:${key}`);
			return asks;
		},
	};
	await createArchiveThreadHandler(adapter)(
		withIdempotencyKey(ArchiveThreadCommand(payload), "k1"),
		{
			dispatch: (action) => dispatched.push(action),
		},
	);
	return { dispatched, calls };
}

describe("ArchiveThreadCommand handler", () => {
	it("is the remote archive_thread command", () => {
		expect(ArchiveThreadCommand({ threadId: "msg_1" })).toMatchObject({
			type: "archive_thread",
			kind: "remote",
		});
	});

	it("calls the adapter with the thread, refuse and the key, and dispatches nothing when it went through", async () => {
		const { dispatched, calls } = await run([], { threadId: "msg_1" });
		expect(calls).toEqual(["msg_1:false:k1"]);
		expect(dispatched).toHaveLength(0);
	});

	it("dispatches the one confirmation when asks are open", async () => {
		const { dispatched } = await run(open, { threadId: "msg_1" });
		expect(dispatched).toEqual([
			closeConfirmationAsked({ threadId: "msg_1", intent: "archive", asks: open, origin: "view" }),
		]);
	});

	it("archive anyway repeats the call with the asks cancelled", async () => {
		const { calls } = await run([], { threadId: "msg_1", anyway: true });
		expect(calls).toEqual(["msg_1:true:k1"]);
	});
});
