import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { CloseConfirmation } from "../../types/thread-lifecycle.types";
import {
	closeConfirmationAsked,
	closeConfirmationDismissed,
	closeConfirmationShown,
	closeConfirmationsReducer,
	selectCloseConfirmation,
	selectLatestCloseConfirmation,
	selectUnshownCommandCentreConfirmation,
} from "../close-confirmations.slice";

const asked = (over: Partial<CloseConfirmation> = {}): CloseConfirmation => ({
	threadId: "msg_1",
	intent: "close",
	asks: [{ askId: "ask_1", question: "Deploy?" }],
	origin: "view",
	...over,
});
const event = (type: string, threadId = "msg_1") =>
	({
		seq: 1,
		type,
		occurred_at: "2026-12-01T10:00:00Z",
		payload: { thread_id: threadId, space_id: "spc_1", reason: "manual" },
	}) as unknown as HubEvent;
const root = (state: ReturnType<typeof closeConfirmationsReducer>) => ({
	closeConfirmations: state,
});

describe("close confirmations", () => {
	it("keeps what the hub refused, by thread, and the latest one", () => {
		const state = closeConfirmationsReducer(undefined, closeConfirmationAsked(asked()));
		expect(selectCloseConfirmation(root(state), "msg_1")).toEqual(asked());
		expect(selectLatestCloseConfirmation(root(state))).toEqual(asked());
		expect(selectCloseConfirmation(root(state), "msg_2")).toBeNull();
	});

	it("a confirmation asked in the command centre is unshown until it is shown", () => {
		let state = closeConfirmationsReducer(
			undefined,
			closeConfirmationAsked(asked({ origin: "command-centre" })),
		);
		expect(selectUnshownCommandCentreConfirmation(root(state))?.threadId).toBe("msg_1");
		state = closeConfirmationsReducer(state, closeConfirmationShown("msg_1"));
		expect(selectUnshownCommandCentreConfirmation(root(state))).toBeNull();
		expect(selectCloseConfirmation(root(state), "msg_1")?.origin).toBe("view");
	});

	it("keeping it open drops it", () => {
		const state = closeConfirmationsReducer(
			closeConfirmationsReducer(undefined, closeConfirmationAsked(asked())),
			closeConfirmationDismissed("msg_1"),
		);
		expect(selectLatestCloseConfirmation(root(state))).toBeNull();
	});

	it("thread.closed ends a close's question, and thread.archived an archive's", () => {
		const closing = closeConfirmationsReducer(undefined, closeConfirmationAsked(asked()));
		expect(
			selectCloseConfirmation(
				root(closeConfirmationsReducer(closing, eventsReceived([event("thread.closed")]))),
				"msg_1",
			),
		).toBeNull();
		const archiving = closeConfirmationsReducer(
			undefined,
			closeConfirmationAsked(asked({ intent: "archive" })),
		);
		const afterClosed = closeConfirmationsReducer(
			archiving,
			eventsReceived([event("thread.closed")]),
		);
		expect(selectCloseConfirmation(root(afterClosed), "msg_1")).not.toBeNull();
		expect(
			selectCloseConfirmation(
				root(closeConfirmationsReducer(afterClosed, eventsReceived([event("thread.archived")]))),
				"msg_1",
			),
		).toBeNull();
	});

	it("another thread's events leave it, and signing out drops everything", () => {
		const state = closeConfirmationsReducer(undefined, closeConfirmationAsked(asked()));
		expect(
			selectCloseConfirmation(
				root(closeConfirmationsReducer(state, eventsReceived([event("thread.closed", "msg_2")]))),
				"msg_1",
			),
		).not.toBeNull();
		expect(
			selectLatestCloseConfirmation(root(closeConfirmationsReducer(state, signedOut()))),
		).toBeNull();
	});
});
