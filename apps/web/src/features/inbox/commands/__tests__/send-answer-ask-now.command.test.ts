import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IPendingAnswerTimers } from "../../adapters/pending-answer-timers.adapter";
import {
	createSendAnswerAskNowHandler,
	SendAnswerAskNowCommand,
} from "../send-answer-ask-now.command";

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

describe("SendAnswerAskNowCommand handler", () => {
	it("ends the window now and dispatches nothing itself", () => {
		const { timers, log } = fakeTimers();
		const dispatched: UnknownAction[] = [];

		createSendAnswerAskNowHandler(timers)(SendAnswerAskNowCommand({ askId: "ask_1" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(log).toEqual(["flush ask_1"]);
		expect(dispatched).toEqual([]);
	});
});
