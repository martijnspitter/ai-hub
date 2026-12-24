import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { withThenOpen } from "@/core/commands/then-open";
import { CreateDirectConversationCommand } from "../../commands/create-direct-conversation.command";
import { conversationActions } from "../conversation.action";

const action = (id: string) => {
	const found = conversationActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("the conversation actions", () => {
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
