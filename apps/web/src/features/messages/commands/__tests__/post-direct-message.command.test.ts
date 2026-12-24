import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IMessagesAdapter } from "../../adapters/messages.adapter";
import { fakeMessagesAdapter } from "../../adapters/messages.adapter.fake";
import { messageSending } from "../../store/pending-messages.slice";
import {
	createPostDirectMessageHandler,
	PostDirectMessageCommand,
} from "../post-direct-message.command";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const input = { spaceId: "spc_dm", threadId: null, body: "Hello **there**", author: anna } as const;
const command = withIdempotencyKey(PostDirectMessageCommand(input), "key-1");

function run(post: IMessagesAdapter["postDirectMessage"], withCommand = command) {
	const dispatched: UnknownAction[] = [];
	const result = createPostDirectMessageHandler(fakeMessagesAdapter({ postDirectMessage: post }))(
		withCommand,
		{
			dispatch: (action) => dispatched.push(action),
		},
	);
	return { result, dispatched };
}

describe("PostDirectMessageCommand handler", () => {
	it("is the remote post_direct_message command", () => {
		expect(PostDirectMessageCommand(input)).toMatchObject({
			type: "post_direct_message",
			kind: "remote",
		});
	});

	it("shows the message at once (one dispatch) and resolves to the posted id", async () => {
		const calls: unknown[][] = [];
		const { result, dispatched } = run(async (...args) => {
			calls.push(args);
			return "msg_new";
		});

		await expect(result).resolves.toBe("msg_new");
		expect(calls).toEqual([["spc_dm", "Hello **there**", "key-1", undefined, undefined]]);
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]).toMatchObject(
			messageSending({ ...input, clientId: "key-1", createdAt: expect.any(String) }),
		);
	});

	it("names the agents it is for in the optimistic message and to the hub, so a retry names them again (#833)", async () => {
		const calls: unknown[][] = [];
		const addressed = withIdempotencyKey(
			PostDirectMessageCommand({ ...input, addressed: ["anna/agent"] }),
			"key-4",
		);
		const { dispatched } = run(async (...args) => {
			calls.push(args);
			return "msg_new";
		}, addressed);

		expect(calls).toEqual([["spc_dm", "Hello **there**", "key-4", undefined, ["anna/agent"]]]);
		expect(dispatched[0]).toMatchObject({ payload: { addressed: ["anna/agent"] } });
	});

	it("holds it for later when it has a time: nothing is shown, and it resolves to the scheduled id (#309)", async () => {
		const calls: unknown[][] = [];
		const later = withIdempotencyKey(
			PostDirectMessageCommand({ ...input, sendAt: "2026-12-17T08:00:00Z" }),
			"key-3",
		);
		const { result, dispatched } = run(async (...args) => {
			calls.push(args);
			return "sch_1";
		}, later);

		await expect(result).resolves.toBe("sch_1");
		expect(calls).toEqual([
			["spc_dm", "Hello **there**", "key-3", "2026-12-17T08:00:00Z", undefined],
		]);
		expect(dispatched).toHaveLength(0);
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
