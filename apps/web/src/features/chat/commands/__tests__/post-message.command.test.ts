import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { withIdempotencyKey } from "@/core/commands/command";
import { fakeChatAdapter } from "../../adapters/chat.adapter.fake";
import { messageSending } from "../../store/pending-messages.slice";
import { createPostMessageHandler, PostMessageCommand } from "../post-message.command";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const input = {
	spaceId: "spc_dev",
	threadId: null,
	body: "Hello **there**",
	author: anna,
} as const;
const baseCommand = withIdempotencyKey(PostMessageCommand(input), "key-1");

function run(
	post: (target: string, body: string, key: string, repo?: string) => Promise<string>,
	command = baseCommand,
) {
	const dispatched: UnknownAction[] = [];
	const result = createPostMessageHandler(fakeChatAdapter({ postMessage: post }))(command, {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched };
}

describe("PostMessageCommand handler", () => {
	it("is the remote post_message command", () => {
		expect(PostMessageCommand(input)).toMatchObject({ type: "post_message", kind: "remote" });
	});

	it("shows the message at once (one dispatch) and resolves to the posted id", async () => {
		const calls: (string | undefined)[][] = [];
		const { result, dispatched } = run(async (...args) => {
			calls.push(args);
			return "msg_new";
		});

		await expect(result).resolves.toBe("msg_new");
		expect(calls).toEqual([["spc_dev", "Hello **there**", "key-1", undefined]]);
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]).toMatchObject(
			messageSending({ ...input, clientId: "key-1", createdAt: expect.any(String) }),
		);
	});

	it("sends the repo chosen for the new thread, and keeps it on the pending message for a retry (#522)", async () => {
		const calls: (string | undefined)[][] = [];
		const withRepo = withIdempotencyKey(
			PostMessageCommand({ ...input, repo: "github.com/acme/api" }),
			"key-2",
		);
		const { result, dispatched } = run(async (...args) => {
			calls.push(args);
			return "msg_new";
		}, withRepo);

		await result;
		expect(calls).toEqual([["spc_dev", "Hello **there**", "key-2", "github.com/acme/api"]]);
		expect(dispatched[0]).toMatchObject({ payload: { repo: "github.com/acme/api" } });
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
