import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { SendAnswerAskNowCommand } from "../../commands/send-answer-ask-now.command";
import { UndoAnswerAskCommand } from "../../commands/undo-answer-ask.command";
import { pendingAnswerActions } from "../pending-answer.action";

const find = <T extends { id: string }>(list: readonly T[], id: string): T => {
	const found = list.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("ask.undo and ask.sendNow (#292)", () => {
	it("undo takes the ask the toast names, or the latest answer when none is named", () => {
		const undo = find(pendingAnswerActions, "ask.undo");

		expect(undo.command(contextOf({ undoAskId: "ask_1" }))).toEqual(
			UndoAnswerAskCommand({ askId: "ask_1" }),
		);
		expect(undo.command(emptyActionContext)).toEqual(UndoAnswerAskCommand({ askId: null }));
	});

	it("send now needs the ask", () => {
		const sendNow = find(pendingAnswerActions, "ask.sendNow");

		expect(sendNow.command(contextOf({ askId: "ask_1" }))).toEqual(
			SendAnswerAskNowCommand({ askId: "ask_1" }),
		);
		expect(sendNow.command(emptyActionContext)).toBeNull();
	});
});
