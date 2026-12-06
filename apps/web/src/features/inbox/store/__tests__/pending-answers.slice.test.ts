import { describe, expect, it } from "vitest";
import { eventsReceived } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import {
	answerDiscarded,
	answerQueued,
	askAnswering,
	pendingAnswersReducer,
} from "../pending-answers.slice";

const queued = { itemId: "inb_1", askId: "ask_1", answer: "approve" };
const waiting = pendingAnswersReducer(undefined, answerQueued(queued));

describe("pendingAnswers slice", () => {
	it("keeps a queued answer as waiting, by ask", () => {
		expect(waiting).toEqual({ ask_1: { ...queued, status: "waiting" } });
	});

	it("marks it sending when its request goes out", () => {
		const state = pendingAnswersReducer(waiting, askAnswering({ itemId: "inb_1", askId: "ask_1" }));

		expect(state.ask_1?.status).toBe("sending");
	});

	it("drops it on undo or a failed send, and ignores nothing waiting", () => {
		expect(pendingAnswersReducer(waiting, answerDiscarded("ask_1"))).toEqual({});
		expect(pendingAnswersReducer(waiting, answerDiscarded(null))).toEqual(waiting);
	});

	it("drops it only when the ask's event arrives, and on sign out", () => {
		const event = (type: string) =>
			eventsReceived([{ type, payload: { ask_id: "ask_1", message_id: "msg_1" } } as never]);

		expect(pendingAnswersReducer(waiting, event("ask.answered"))).toEqual({});
		expect(pendingAnswersReducer(waiting, event("ask.expired"))).toEqual({});
		expect(pendingAnswersReducer(waiting, event("inbox.item_done"))).toEqual(waiting);
		expect(pendingAnswersReducer(waiting, signedOut())).toEqual({});
	});
});
