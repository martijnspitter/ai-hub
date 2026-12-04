import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import { CommandBus } from "@/core/commands/command-bus";
import { createSettleMiddleware } from "@/core/middleware/settle.middleware";
import { PostMessageCommand } from "../../commands/post-message.command";
import { ReplyToThreadCommand } from "../../commands/reply-to-thread.command";
import { pendingMessageSettlers } from "../pending-message-settlers";
import { pendingMessageSettled } from "../pending-messages.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const input = { spaceId: "spc_dev", threadId: null, body: "Hi", author: anna } as const;

function bus(handler: () => Promise<string>) {
	const dispatched: unknown[] = [];
	const commandBus = new CommandBus(
		(action) => dispatched.push(action),
		[createSettleMiddleware((action) => dispatched.push(action), pendingMessageSettlers)],
	);
	commandBus.register(PostMessageCommand, handler);
	commandBus.register(ReplyToThreadCommand, handler);
	return { commandBus, dispatched };
}

describe("pending message settlers", () => {
	it("settle a post with the posted id, under the post's idempotency key", async () => {
		const { commandBus, dispatched } = bus(async () => "msg_1");

		await commandBus.execute(withIdempotencyKey(PostMessageCommand(input), "key-1"));

		expect(dispatched).toEqual([
			pendingMessageSettled({ clientId: "key-1", result: { ok: true, messageId: "msg_1" } }),
		]);
	});

	it("settle a reply the same way", async () => {
		const { commandBus, dispatched } = bus(async () => "msg_2");

		await commandBus.execute(
			withIdempotencyKey(ReplyToThreadCommand({ ...input, threadId: "msg_root" }), "key-2"),
		);

		expect(dispatched).toEqual([
			pendingMessageSettled({ clientId: "key-2", result: { ok: true, messageId: "msg_2" } }),
		]);
	});
});
