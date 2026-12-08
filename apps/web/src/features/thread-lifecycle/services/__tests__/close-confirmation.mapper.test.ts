import { describe, expect, it } from "vitest";
import { toCloseConfirmationViewModel, toCloseConfirmViewData } from "../close-confirmation.mapper";

const one = {
	threadId: "msg_1",
	intent: "close",
	origin: "view",
	asks: [{ askId: "ask_1", question: "Deploy?" }],
} as const;

describe("close confirmation", () => {
	it("says how many questions are open, and what anyway does", () => {
		expect(toCloseConfirmationViewModel(one)).toMatchObject({
			message: "1 question for you is still open: answer it, or close anyway",
			confirmLabel: "Close anyway",
			questions: ["Deploy?"],
		});
		expect(
			toCloseConfirmationViewModel({
				...one,
				intent: "archive",
				asks: [...one.asks, { askId: "ask_2", question: "Merge?" }],
			}),
		).toMatchObject({
			message: "2 questions for you are still open: answer them, or archive anyway",
			confirmLabel: "Archive anyway",
		});
	});

	it("the command centre lists close anyway first, then keeping it open", () => {
		const data = toCloseConfirmViewData(one);
		expect(data.items.map((item) => item.actions.primary.actionId)).toEqual([
			"thread.confirm",
			"thread.keepOpen",
		]);
		expect(toCloseConfirmViewData(null).items).toEqual([]);
	});
});
