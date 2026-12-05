import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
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

	it("close clears the picker", () => {
		expect(find("reaction.close").command(contextOf({ reactScope: "message-react:t" }))).toEqual(
			ChangeSelectionCommand({ scope: "message-react:t", move: "clear", ids: [] }),
		);
		expect(find("reaction.close").command(emptyActionContext)).toBeNull();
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
