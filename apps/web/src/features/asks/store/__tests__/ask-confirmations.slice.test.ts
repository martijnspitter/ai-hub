import { describe, expect, it } from "vitest";
import { viewScopeEnded } from "@/core/store/view-scope";
import {
	askConfirmationChanged,
	askConfirmationsReducer,
	selectAskConfirmation,
} from "../ask-confirmations.slice";

const confirmation = { itemId: "inb_1", askId: "ask_1", answer: "approve" };
const confirmationOf = (state: ReturnType<typeof askConfirmationsReducer>, scope: string) =>
	selectAskConfirmation({ askConfirmations: state }, scope);

describe("askConfirmations slice", () => {
	it("keeps the answer waiting for confirmation, per view scope", () => {
		const state = askConfirmationsReducer(
			undefined,
			askConfirmationChanged({ scope: "s1", confirmation }),
		);

		expect(confirmationOf(state, "s1")).toEqual(confirmation);
		expect(confirmationOf(state, "s2")).toBeNull();
	});

	it("drops it when confirmed or cancelled, and when the view scope ends", () => {
		const waiting = askConfirmationsReducer(
			undefined,
			askConfirmationChanged({ scope: "s1", confirmation }),
		);

		expect(
			confirmationOf(
				askConfirmationsReducer(
					waiting,
					askConfirmationChanged({ scope: "s1", confirmation: null }),
				),
				"s1",
			),
		).toBeNull();
		expect(confirmationOf(askConfirmationsReducer(waiting, viewScopeEnded("s1")), "s1")).toBeNull();
	});
});
