// The thread of #387's specs: an agent asks questions, its owner answers them in a row.
import type { Page } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	annasAgent,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadActivity,
	mockThreadSessions,
	mockWorkStatus,
	thread,
} from "./hub-mocks";

type Message = components["schemas"]["Message"];
type Answers = components["schemas"]["MessageAnswers"];

const dev = channel("dev", "Building the hub with the hub");

/** The thread of the round-3 report: an agent asks questions, its owner answers them in a row. */
export function answerThread(): { root: Message; messages: Message[] } {
	const root = message(
		"msg_root",
		"msg_root",
		annasAgent,
		"Four questions.",
		"2026-12-06T10:00:00Z",
	);
	const questions = ["one", "two", "three"].map((name, i) =>
		message(
			`msg_q_${name}`,
			"msg_root",
			annasAgent,
			`Ask: may I start slice ${name}?`,
			`2026-12-06T10:0${i + 1}:00Z`,
		),
	);
	const answer = (
		id: string,
		minute: number,
		body: string,
		answers: Omit<Answers, "ask_id"> & { ask_id?: string },
	): Message => ({
		...message(id, "msg_root", bob, body, `2026-12-06T10:${minute}:00Z`),
		answers: { ask_id: `ask_${id}`, ...answers },
	});
	const answers = [
		answer("msg_a_one", 11, "**not now** (answer to ask_msg_a_one)", {
			question_message_id: "msg_q_one",
			question: "Ask: may I start slice one?",
			kind: "choice",
			answer: "later",
			answer_label: "not now",
		}),
		answer("msg_a_two", 12, "**not now** (answer to ask_msg_a_two)", {
			question_message_id: "msg_q_two",
			question: "Ask: may I start slice two?",
			kind: "choice",
			answer: "later",
			answer_label: "not now",
		}),
		answer("msg_a_three", 13, "**Approved** (answer to ask_msg_a_three)", {
			question_message_id: "msg_q_three",
			question: "Ask: may I start slice three?",
			kind: "approve",
			answer: "approve",
			answer_label: "Approved",
		}),
		answer("msg_a_reply", 14, "After lunch, please.", {
			question_message_id: "msg_q_three",
			question: "Ask: may I start slice three?",
			kind: "text",
			answer: "After lunch, please.",
			answer_label: "After lunch, please.",
		}),
		answer("msg_a_gone", 15, "**B · Postgres** (answer to ask_msg_a_gone)", {
			question_message_id: "msg_q_deleted",
			question: "",
			kind: "choice",
			answer: "b",
			answer_label: "B · Postgres",
		}),
	];
	return { root, messages: [root, ...questions, ...answers] };
}

export async function mockAnswerThread(page: Page) {
	const { root, messages } = answerThread();
	const open = thread(root, messages.length - 1, "2026-12-06T10:15:00Z");
	await mockServerInfo(page);
	await mockSession(page);
	await mockWorkStatus(page, () => []);
	await mockThreadSessions(page, []);
	await mockThreadActivity(page, "msg_root");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [open]);
	await mockThread(page, open, messages);
}
