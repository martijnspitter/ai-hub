import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { askAnswerNotesReducer, selectAskAnswerNotes } from "../ask-answer-notes.slice";
import { askRead } from "../ask-reads.slice";

const envelope = (seq: number) => ({
	seq,
	id: `evt_${seq}`,
	occurred_at: "2026-12-14T11:42:00Z",
	actor: { id: "usr_anna", type: "user" as const, handle: "anna", display_name: "Anna" },
	subject: "thread:msg_root",
});

const answered = (seq: number, askId: string, note?: string): HubEvent =>
	({
		...envelope(seq),
		type: "ask.answered",
		payload: {
			ask_id: askId,
			message_id: `msg_q_${askId}`,
			answer: "B",
			answered_by: "usr_anna",
			answer_message_id: `msg_a_${askId}`,
			...(note === undefined ? {} : { note }),
		},
	}) as HubEvent;

const deleted = (seq: number, messageId: string, threadId: string, authorId: string): HubEvent =>
	({
		...envelope(seq),
		type: "message.deleted",
		payload: {
			message_id: messageId,
			thread_id: threadId,
			space_id: "spc_dev",
			author_id: authorId,
		},
	}) as HubEvent;

const read = (askId: string, note: string | null) =>
	askRead({
		askId,
		details: null,
		answerNote: note === null ? null : { note, threadId: "msg_root", answeredBy: "usr_anna" },
	});

const notes = (state: ReturnType<typeof askAnswerNotesReducer>) =>
	selectAskAnswerNotes({ askAnswerNotes: state });

describe("askAnswerNotes slice (#734)", () => {
	it("keeps the note an answer came with, by ask, from `ask.answered`", () => {
		const state = askAnswerNotesReducer(
			undefined,
			eventsReceived([answered(1, "ask_1", "but then also more commands"), answered(2, "ask_2")]),
		);
		expect(notes(state)).toEqual({ ask_1: "but then also more commands" });
	});

	it("keeps the note of an ask read by id (an answer from before this page loaded)", () => {
		let state = askAnswerNotesReducer(undefined, read("ask_1", "the note"));
		state = askAnswerNotesReducer(state, read("ask_2", null));
		expect(notes(state)).toEqual({ ask_1: "the note" });
	});

	it("drops the note when its answer message is deleted, and only then (#406)", () => {
		let state = askAnswerNotesReducer(
			undefined,
			eventsReceived([answered(1, "ask_1", "one"), answered(2, "ask_2", "two")]),
		);
		state = askAnswerNotesReducer(
			state,
			eventsReceived([deleted(3, "msg_other", "msg_root", "usr_anna")]),
		);
		expect(notes(state)).toEqual({ ask_1: "one", ask_2: "two" });
		state = askAnswerNotesReducer(
			state,
			eventsReceived([deleted(4, "msg_a_ask_1", "msg_root", "usr_anna")]),
		);
		expect(notes(state)).toEqual({ ask_2: "two" });
	});

	it("drops a read note when the person who answered deletes a message of theirs in its thread", () => {
		// `get_ask` doesn't name the answer message: the answer is one of that person's messages in that thread, so
		// the note goes rather than outlive it. Someone else's message, or another thread, leaves it.
		let state = askAnswerNotesReducer(undefined, read("ask_1", "the note"));
		state = askAnswerNotesReducer(
			state,
			eventsReceived([
				deleted(1, "msg_x", "msg_root", "usr_bob"),
				deleted(2, "msg_y", "msg_elsewhere", "usr_anna"),
			]),
		);
		expect(notes(state)).toEqual({ ask_1: "the note" });
		state = askAnswerNotesReducer(
			state,
			eventsReceived([deleted(3, "msg_a", "msg_root", "usr_anna")]),
		);
		expect(notes(state)).toEqual({});
	});

	it("a read older than the live answer doesn't replace what the event said", () => {
		let state = askAnswerNotesReducer(undefined, eventsReceived([answered(1, "ask_1", "live")]));
		state = askAnswerNotesReducer(state, read("ask_1", null));
		state = askAnswerNotesReducer(state, read("ask_1", "stale"));
		expect(notes(state)).toEqual({ ask_1: "live" });
		state = askAnswerNotesReducer(
			state,
			eventsReceived([deleted(2, "msg_a_ask_1", "msg_root", "usr_anna")]),
		);
		expect(notes(state)).toEqual({});
	});

	it("goes on sign out", () => {
		const state = askAnswerNotesReducer(undefined, read("ask_1", "the note"));
		expect(notes(askAnswerNotesReducer(state, signedOut()))).toEqual({});
	});
});
