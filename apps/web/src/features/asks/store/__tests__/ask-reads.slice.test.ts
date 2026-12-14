import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { askRead, askReadsReducer, selectReadAskDetails } from "../ask-reads.slice";

const details = { context: "Why", analyses: [], recommendation: null, noCodeReason: null };

describe("askReads slice", () => {
	it("keeps what each ask carries, and that one carries nothing", () => {
		let state = askReadsReducer(undefined, askRead({ askId: "ask_1", details, answerNote: null }));
		state = askReadsReducer(state, askRead({ askId: "ask_2", details: null, answerNote: null }));
		expect(state).toEqual({ ask_1: details, ask_2: null });
		expect(selectReadAskDetails({ askReads: state })).toEqual({ ask_1: details });
	});

	it("goes on sign out", () => {
		const state = askReadsReducer(
			undefined,
			askRead({ askId: "ask_1", details, answerNote: null }),
		);
		expect(askReadsReducer(state, signedOut())).toEqual({});
	});
});
