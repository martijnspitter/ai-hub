import { describe, expect, it } from "vitest";
import { toPendingAnswerViewModel } from "../pending-answer.mapper";

describe("the toast of an answer that can still be undone", () => {
	it("says the answer as on its button", () => {
		expect(toPendingAnswerViewModel("approve", false)).toBe("Answered: Approve");
		expect(toPendingAnswerViewModel("SQLite", false)).toBe("Answered: SQLite");
	});

	it("says a note goes with it, so a lost or wrong note can still be undone (#734)", () => {
		expect(toPendingAnswerViewModel("approve", true)).toBe("Answered: Approve, with a note");
		expect(toPendingAnswerViewModel("SQLite", true)).toBe("Answered: SQLite, with a note");
	});
});
