import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { withThenOpen } from "@/core/commands/then-open";
import { CreateDirectConversationCommand } from "../../commands/create-direct-conversation.command";
import { PostDirectMessageCommand } from "../../commands/post-direct-message.command";
import { PostMessageCommand } from "../../commands/post-message.command";
import { ReplyToThreadCommand } from "../../commands/reply-to-thread.command";
import { toSendContext } from "../../services/send-context.mapper";
import { messageActions } from "../message.action";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const action = (id: string) => {
	const found = messageActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};
const send = (input: Parameters<typeof toSendContext>[0]) =>
	action("message.send").command(contextOf(toSendContext(input)));

describe("message.send", () => {
	it("starts a thread in a channel with post_message", () => {
		const command = send({
			kind: "channel",
			spaceId: "spc_dev",
			threadId: null,
			body: "Hi",
			author: anna,
		});

		expect(command).toEqual(
			PostMessageCommand({ spaceId: "spc_dev", threadId: null, body: "Hi", author: anna }),
		);
	});

	it("starts a thread in a direct conversation with post_direct_message", () => {
		const command = send({
			kind: "direct",
			spaceId: "spc_dm",
			threadId: null,
			body: "Hi",
			author: anna,
		});

		expect(command).toEqual(
			PostDirectMessageCommand({ spaceId: "spc_dm", threadId: null, body: "Hi", author: anna }),
		);
	});

	it("names the agents a new direct thread is for (#833)", () => {
		const command = send({
			kind: "direct",
			spaceId: "spc_dm",
			threadId: null,
			body: "Hi",
			author: anna,
			addressed: ["anna/agent"],
		});

		expect(command).toEqual(
			PostDirectMessageCommand({
				spaceId: "spc_dm",
				threadId: null,
				body: "Hi",
				author: anna,
				addressed: ["anna/agent"],
			}),
		);
	});

	it("replies in a thread with reply_to_thread", () => {
		const command = send({
			kind: "channel",
			spaceId: "spc_dev",
			threadId: "msg_root",
			body: "Hi",
			author: anna,
		});

		expect(command).toEqual(
			ReplyToThreadCommand({ spaceId: "spc_dev", threadId: "msg_root", body: "Hi", author: anna }),
		);
	});

	it("retries with the first idempotency key", () => {
		const command = send({
			kind: "channel",
			spaceId: "spc_dev",
			threadId: null,
			body: "Hi",
			author: anna,
			clientId: "key-1",
		});

		expect(command?.meta.idempotencyKey).toBe("key-1");
	});

	it("from the New thread form fails quietly and carries the repo chosen: the form shows the refusal itself (#769)", () => {
		const context = {
			...toSendContext({
				kind: "channel",
				spaceId: "spc_dev",
				threadId: null,
				body: "Hi",
				author: anna,
				repo: "github.com/acme/api",
				clientId: "key-1",
			}),
			form: "true",
		};
		const command = action("message.send").command(contextOf(context));

		expect(command?.meta).toMatchObject({ quietFailure: true, idempotencyKey: "key-1" });
		expect(command?.payload).toMatchObject({ repo: "github.com/acme/api" });
	});

	it("with a time holds the message for later in each of the three places, and fails quietly (#309)", () => {
		const sendAt = "2026-12-17T08:00:00.000Z";
		const later = (kind: "channel" | "direct", threadId: string | null) =>
			action("message.send").command(
				contextOf({
					...toSendContext({ kind, spaceId: "spc_x", threadId, body: "Hi", author: anna, sendAt }),
					form: "true",
				}),
			);

		expect(later("channel", null)).toMatchObject({
			type: "post_message",
			meta: { quietFailure: true },
			payload: { sendAt },
		});
		expect(later("direct", null)).toMatchObject({
			type: "post_direct_message",
			payload: { sendAt },
		});
		expect(later("channel", "msg_root")).toMatchObject({
			type: "reply_to_thread",
			payload: { sendAt },
		});
	});

	it("sends now without a time", () => {
		const command = send({
			kind: "channel",
			spaceId: "spc_dev",
			threadId: null,
			body: "Hi",
			author: anna,
		});
		expect(command?.payload).not.toHaveProperty("sendAt");
	});

	it("creates nothing without a space, a body or an author", () => {
		expect(action("message.send").command(contextOf({}))).toBeNull();
	});
});

describe("message.send answering an ask", () => {
	it("a reply names the ask it answers (#271)", () => {
		const command = send({
			kind: "channel",
			spaceId: "spc_dev",
			threadId: "msg_root",
			body: "Thursday.",
			author: anna,
			answersAskId: "ask_1",
		});

		expect(command).toEqual(
			ReplyToThreadCommand({
				spaceId: "spc_dev",
				threadId: "msg_root",
				body: "Thursday.",
				author: anna,
				answersAskId: "ask_1",
			}),
		);
	});
});

describe("the other message actions", () => {
	it("message.toggleAnswer flips the draft's 'reply without answering' (#271)", () => {
		const toggle = action("message.toggleAnswer");
		expect(toggle.where).toBe("composer-ask");
		expect(toggle.command(contextOf({ scope: "c1", withoutAnswer: "false" }))).toMatchObject({
			type: "change_draft",
			payload: { scope: "c1", change: { withoutAnswer: true } },
		});
		expect(toggle.command(contextOf({ scope: "c1", withoutAnswer: "true" }))).toMatchObject({
			payload: { change: { withoutAnswer: false } },
		});
		expect(toggle.command(contextOf({}))).toBeNull();
	});

	it("discard drops a pending message", () => {
		expect(action("message.discard").command(contextOf({ clientId: "key-1" }))).toMatchObject({
			type: "discard_pending_message",
			payload: { clientId: "key-1" },
		});
	});

	it("conversation.start starts a conversation with the handles", () => {
		expect(
			action("conversation.start").command(contextOf({ handles: "bob,carol/agent" })),
		).toMatchObject({
			type: "create_direct_conversation",
			payload: { handles: ["bob", "carol/agent"] },
		});
	});

	it("conversation.start opens the conversation when asked to", () => {
		expect(
			action("conversation.start").command(contextOf({ handles: "bob", open: "true" })),
		).toEqual(withThenOpen(CreateDirectConversationCommand({ handles: ["bob"] })));
	});

	it("conversation.new opens the command centre in the direct view", () => {
		expect(action("conversation.new").command(contextOf({}))).toMatchObject({
			type: "open_command_view",
			payload: { view: "chat.direct" },
		});
		expect(action("conversation.new").keybinding).toBe("g d");
	});

	it("conversation.loadOlderThreads pages back after a cursor", () => {
		expect(
			action("conversation.loadOlderThreads").command(
				contextOf({ conversationId: "spc_dm", after: "c1" }),
			),
		).toMatchObject({
			type: "list_direct_conversation_threads",
			payload: { conversationId: "spc_dm", after: "c1" },
		});
	});
});
