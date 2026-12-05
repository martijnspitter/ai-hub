import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { withIdempotencyKey } from "@/core/commands/command";
import { fakeChatAdapter } from "../../adapters/chat.adapter.fake";
import { messageSending } from "../../store/pending-messages.slice";
import { createReplyToThreadHandler, ReplyToThreadCommand } from "../reply-to-thread.command";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const input = {
	spaceId: "spc_dev",
	threadId: "msg_root",
	body: "Hello **there**",
	author: anna,
} as const;
const command = withIdempotencyKey(ReplyToThreadCommand(input), "key-1");

function run(post: (target: string, body: string, key: string) => Promise<string>) {
	const dispatched: UnknownAction[] = [];
	const result = createReplyToThreadHandler(fakeChatAdapter({ replyToThread: post }))(command, {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched };
}

describe("ReplyToThreadCommand handler", () => {
	it("is the remote reply_to_thread command", () => {
		expect(ReplyToThreadCommand(input)).toMatchObject({ type: "reply_to_thread", kind: "remote" });
	});

	it("shows the message at once (one dispatch) and resolves to the posted id", async () => {
		const calls: string[][] = [];
		const { result, dispatched } = run(async (...args) => {
			calls.push(args);
			return "msg_new";
		});

		await expect(result).resolves.toBe("msg_new");
		expect(calls).toEqual([["msg_root", "Hello **there**", "key-1", undefined]]);
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]).toMatchObject(
			messageSending({ ...input, clientId: "key-1", createdAt: expect.any(String) }),
		);
	});

	it("sends the ask it answers to the adapter (#271)", async () => {
		const calls: unknown[][] = [];
		const answering = withIdempotencyKey(
			ReplyToThreadCommand({ ...input, answersAskId: "ask_1" }),
			"key-2",
		);
		await createReplyToThreadHandler(
			fakeChatAdapter({
				replyToThread: async (...args: unknown[]) => {
					calls.push(args);
					return "msg_new";
				},
			}),
		)(answering, { dispatch: () => undefined });

		expect(calls).toEqual([["msg_root", "Hello **there**", "key-2", "ask_1"]]);
	});

	it("dispatches only the optimistic message when the hub refuses it", async () => {
		const problem = new HubApiProblem({
			type: "about:blank",
			title: "Secret detected",
			status: 422,
			code: "secret_detected",
		});
		const { result, dispatched } = run(() => Promise.reject(problem));

		await expect(result).rejects.toBe(problem);
		expect(dispatched).toHaveLength(1);
	});
});
