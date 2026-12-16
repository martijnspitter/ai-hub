import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import {
	type IPendingAnswerTimers,
	undoWindowMs,
} from "../../adapters/pending-answer-timers.adapter";
import { answerQueued } from "../../store/pending-answers.slice";
import { createQueueAnswerAskHandler, QueueAnswerAskCommand } from "../queue-answer-ask.command";

function fakeTimers() {
	const log: string[] = [];
	let send: (() => void) | null = null;
	const timers: IPendingAnswerTimers = {
		schedule: (askId, ms, callback) => {
			log.push(`schedule ${askId} ${ms}`);
			send = callback;
		},
		cancel: (askId) => {
			log.push(`cancel ${askId}`);
			return true;
		},
		cancelLatest: () => {
			log.push("cancelLatest");
			return "ask_9";
		},
		flush: (askId) => void log.push(`flush ${askId}`),
		flushAll: () => undefined,
	};
	return { timers, log, fire: () => send?.() };
}

const payload = { itemId: "inb_1", askId: "ask_1", answer: "approve" };

describe("QueueAnswerAskCommand handler", () => {
	it("is a local queue_answer_ask command", () => {
		expect(QueueAnswerAskCommand(payload)).toMatchObject({
			type: "queue_answer_ask",
			kind: "local",
		});
	});

	it("stores the answer as waiting (one dispatch), sends nothing now and sends when the window ends", () => {
		const { timers, log, fire } = fakeTimers();
		const dispatched: UnknownAction[] = [];
		const sent: unknown[] = [];

		createQueueAnswerAskHandler(timers, (answer) => sent.push(answer))(
			QueueAnswerAskCommand(payload),
			{
				dispatch: (action) => dispatched.push(action),
			},
		);

		expect(dispatched).toEqual([answerQueued(payload)]);
		expect(log).toEqual([`schedule ask_1 ${undoWindowMs}`]);
		expect(sent).toEqual([]);
		fire();
		expect(sent).toEqual([payload]);
	});

	it("keeps the note with the waiting answer and sends it along (#406)", () => {
		const { timers, fire } = fakeTimers();
		const dispatched: UnknownAction[] = [];
		const sent: unknown[] = [];
		const withNote = { ...payload, note: "Keep the old endpoint for a week." };

		createQueueAnswerAskHandler(timers, (answer) => sent.push(answer))(
			QueueAnswerAskCommand(withNote),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(dispatched).toEqual([answerQueued(withNote)]);
		fire();
		expect(sent).toEqual([withNote]);
	});
});
