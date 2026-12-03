import { describe, expect, it } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { ChangeDraftCommand } from "../../commands/change-draft.command";
import { ToggleThreadListCommand } from "../../commands/toggle-thread-list.command";
import { ChatService } from "../chat.service";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function bus(answers: Record<string, CommandResult<unknown>>) {
	const executed: AnyCommand[] = [];
	const fake: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			return (answers[command.type] ?? { ok: true, value: undefined }) as never;
		},
	};
	return { fake, executed };
}

describe("ChatService.send", () => {
	it("starts the conversation with your agent on the first message, then posts it with one key", async () => {
		const { fake, executed } = bus({
			create_direct_conversation: { ok: true, value: "spc_self" },
			post_direct_message: { ok: true, value: "msg_1" },
		});
		const service = new ChatService(fake, () => "key-1");

		const result = await service.send({
			target: { kind: "self", conversationId: null, partnerHandle: "anna/agent" },
			threadId: null,
			body: "Hi",
			author: anna,
		});

		expect(result).toEqual({ ok: true, value: "msg_1" });
		expect(executed.map((command) => command.type)).toEqual([
			"create_direct_conversation",
			"list_direct_conversations",
			"post_direct_message",
			"settle_pending_message",
		]);
		expect(executed[0]?.payload).toEqual({ handles: ["anna/agent"] });
		expect(executed[2]).toMatchObject({
			payload: { spaceId: "spc_self", threadId: null, body: "Hi" },
			meta: { idempotencyKey: "key-1" },
		});
		expect(executed[3]?.payload).toEqual({
			clientId: "key-1",
			result: { ok: true, messageId: "msg_1" },
		});
	});

	it("replies in a thread, and records a refusal on the pending message", async () => {
		const failure = { code: "secret_detected", title: "Secret detected", hint: "Remove it." };
		const { fake, executed } = bus({ reply_to_thread: { ok: false, failure } });
		const service = new ChatService(fake, () => "key-2");

		const result = await service.send({
			target: { kind: "channel", channelId: "spc_dev" },
			threadId: "msg_root",
			body: "token …",
			author: anna,
		});

		expect(result).toEqual({ ok: false, failure });
		expect(executed.map((command) => command.type)).toEqual([
			"reply_to_thread",
			"settle_pending_message",
		]);
		expect(executed[1]?.payload).toEqual({ clientId: "key-2", result: { ok: false, failure } });
	});

	it("retries with the message's first key, and posts new channel threads with post_message", async () => {
		const { fake, executed } = bus({ post_message: { ok: true, value: "msg_2" } });
		const service = new ChatService(fake, () => "unused");

		await service.send({
			target: { kind: "channel", channelId: "spc_dev" },
			threadId: null,
			body: "again",
			author: anna,
			clientId: "key-1",
		});

		expect(executed[0]).toMatchObject({ type: "post_message", meta: { idempotencyKey: "key-1" } });
	});
});

describe("ChatService.loadOlderThreads", () => {
	it("pages back through a channel with list_threads and a conversation with list_direct_conversation_threads", async () => {
		const { fake, executed } = bus({});
		const service = new ChatService(fake);

		await service.loadOlderThreads({ kind: "channel", channelId: "spc_dev" }, "c1");
		await service.loadOlderThreads({ kind: "direct", conversationId: "spc_dm" }, "d1");

		expect(executed.map(({ type, payload }) => ({ type, payload }))).toEqual([
			{ type: "list_threads", payload: { channel: "spc_dev", after: "c1" } },
			{
				type: "list_direct_conversation_threads",
				payload: { conversationId: "spc_dm", after: "d1" },
			},
		]);
	});
});

describe("ChatService.loadSpace", () => {
	it("loads a channel by name, else a direct conversation by id, else nothing", async () => {
		const { fake, executed } = bus({});
		const service = new ChatService(fake);

		await service.loadSpace("dev", null);
		await service.loadSpace(null, "spc_dm");
		await expect(service.loadSpace(null, null)).resolves.toEqual({ ok: true, value: undefined });

		expect(executed.map(({ type, payload }) => ({ type, payload }))).toEqual([
			{ type: "list_threads", payload: { channel: "dev" } },
			{ type: "list_direct_conversation_threads", payload: { conversationId: "spc_dm" } },
		]);
	});
});

describe("ChatService.changeDraft", () => {
	it("changes a composer's draft with ChangeDraftCommand", async () => {
		const { fake, executed } = bus({});

		await new ChatService(fake).changeDraft("s1", { text: "hi", caret: 2 });

		expect(executed).toEqual([
			ChangeDraftCommand({ scope: "s1", change: { text: "hi", caret: 2 } }),
		]);
	});
});

describe("ChatService.toggleThreadList", () => {
	it("hides or shows a chat's thread list with ToggleThreadListCommand", async () => {
		const { fake, executed } = bus({});

		await new ChatService(fake).toggleThreadList("s1");

		expect(executed).toEqual([ToggleThreadListCommand("s1")]);
	});
});
