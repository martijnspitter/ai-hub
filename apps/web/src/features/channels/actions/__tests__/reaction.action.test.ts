import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext, isAvailable } from "@/core/actions/action";
import { ChangeSelectionCommand } from "@/core/commands/change-selection.command";
import { AddReactionCommand } from "../../commands/add-reaction.command";
import { RemoveReactionCommand } from "../../commands/remove-reaction.command";
import { reactionActions } from "../reaction.action";

const find = (id: string) => {
	const found = reactionActions.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("reaction actions (#359)", () => {
	it("r opens the picker of the message the thread published", () => {
		const pick = find("reaction.pick");
		expect(pick.keybinding).toBe("r");
		expect(pick.where).toBe("thread");
		expect(pick.command(contextOf({ messageId: "msg_1", reactScope: "message-react:t" }))).toEqual(
			ChangeSelectionCommand({
				scope: "message-react:t",
				move: "set",
				ids: ["msg_1"],
				id: "msg_1",
			}),
		);
		expect(pick.command(contextOf({ reactScope: "message-react:t" }))).toBeNull();
		expect(pick.command(emptyActionContext)).toBeNull();
	});

	it("close clears an open picker", () => {
		const close = find("reaction.close");
		expect(
			close.command(contextOf({ reactScope: "message-react:t", reactingMessageId: "msg_1" })),
		).toEqual(ChangeSelectionCommand({ scope: "message-react:t", move: "clear", ids: [] }));
		expect(close.command(emptyActionContext)).toBeNull();
	});

	it("close is not available while no picker is open, so ⌘K doesn't list it (#681)", () => {
		const close = find("reaction.close");
		const thread = (data: Record<string, string>) => ({ contexts: ["thread"], data });
		expect(isAvailable(close, thread({ reactScope: "message-react:t" }))).toBe(false);
		expect(
			isAvailable(close, thread({ reactScope: "message-react:t", reactingMessageId: "" })),
		).toBe(false);
		expect(
			isAvailable(close, thread({ reactScope: "message-react:t", reactingMessageId: "msg_1" })),
		).toBe(true);
	});

	it("add and remove carry the message and the emoji", () => {
		const data = { messageId: "msg_1", emoji: "👍" };
		expect(find("reaction.add").command(contextOf(data))).toEqual(
			AddReactionCommand({ messageId: "msg_1", emoji: "👍" }),
		);
		expect(find("reaction.remove").command(contextOf(data))).toEqual(
			RemoveReactionCommand({ messageId: "msg_1", emoji: "👍" }),
		);
		expect(find("reaction.add").command(contextOf({ messageId: "msg_1" }))).toBeNull();
		expect(find("reaction.remove").command(emptyActionContext)).toBeNull();
	});
});
