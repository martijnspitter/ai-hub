import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IPendingAnswerTimers } from "../../adapters/pending-answer-timers.adapter";
import { answerDiscarded } from "../../store/pending-answers.slice";
import { createUndoAnswerAskHandler, UndoAnswerAskCommand } from "../undo-answer-ask.command";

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

describe("UndoAnswerAskCommand handler", () => {
	it("cancels the ask's timer and discards the answer (one dispatch)", () => {
		const { timers, log } = fakeTimers();
		const dispatched: UnknownAction[] = [];

		createUndoAnswerAskHandler(timers)(UndoAnswerAskCommand({ askId: "ask_1" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(log).toEqual(["cancel ask_1"]);
		expect(dispatched).toEqual([answerDiscarded("ask_1")]);
	});

	it("undoes the answer given last when no ask is named (one dispatch)", () => {
		const { timers, log } = fakeTimers();
		const dispatched: UnknownAction[] = [];

		createUndoAnswerAskHandler(timers)(UndoAnswerAskCommand({ askId: null }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(log).toEqual(["cancelLatest"]);
		expect(dispatched).toEqual([answerDiscarded("ask_9")]);
	});
});
