import { describe, expect, it } from "vitest";
import type { Message, MessageAnswers } from "@/features/channels";
import { toAnswerLine } from "../answer-line.mapper";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const threadPath = "/channels/dev/threads/msg_root";

const base: MessageAnswers = {
	askId: "ask_1",
	questionMessageId: "msg_q1",
	question: "Which database?",
	kind: "choice",
	answer: "b",
	answerLabel: "B · Postgres",
};

function answering(
	answers: MessageAnswers | undefined,
	body = "**B · Postgres** (answer to ask_1)",
): Message {
	return {
		id: "msg_a1",
		threadId: "msg_root",
		channelId: "spc_dev",
		author: anna,
		body,
		via: null,
		createdAt: "2026-12-06T10:00:00Z",
		version: 1,
		...(answers ? { answers } : {}),
	};
}

describe("toAnswerLine", () => {
	it("a choice answer is a line that links to the question's card", () => {
		expect(toAnswerLine(answering(base), threadPath)).toEqual({
			mode: "line",
			question: "Which database?",
			label: "B · Postgres",
			note: null,
			path: "/channels/dev/threads/msg_root?message=msg_q1",
		});
	});

	it("an approval is a line with its label", () => {
		const line = toAnswerLine(
			answering({ ...base, kind: "approve", answer: "approve", answerLabel: "Approved" }),
			threadPath,
		);
		expect(line).toMatchObject({ mode: "line", label: "Approved" });
	});

	it("a text answer given in the inbox is a line", () => {
		const line = toAnswerLine(
			answering(
				{ ...base, kind: "text", answer: "not now", answerLabel: "not now" },
				"**not now** (answer to ask_1)",
			),
			threadPath,
		);
		expect(line).toMatchObject({ mode: "line", label: "not now" });
	});

	it("a reply that answers a text ask keeps the person's own words, with a link above", () => {
		const line = toAnswerLine(
			answering(
				{
					...base,
					kind: "text",
					answer: "Tomorrow, after lunch",
					answerLabel: "Tomorrow, after lunch",
				},
				"Tomorrow, after lunch",
			),
			threadPath,
		);
		expect(line).toMatchObject({ mode: "reply", question: "Which database?" });
	});

	it("a deleted question has no text and no link", () => {
		expect(toAnswerLine(answering({ ...base, question: "" }), threadPath)).toEqual({
			mode: "line",
			question: "",
			label: "B · Postgres",
			note: null,
			path: "",
		});
	});

	it("a long question is truncated on one line", () => {
		const line = toAnswerLine(
			answering({
				...base,
				question: `Which   database\nshould we use for the ${"very ".repeat(30)}big thing?`,
			}),
			threadPath,
		);
		expect(line?.question).not.toContain("\n");
		expect(line?.question.length).toBeLessThanOrEqual(80);
		expect(line?.question.endsWith("…")).toBe(true);
	});

	it("has no link where there is no thread path (the timeline)", () => {
		expect(toAnswerLine(answering(base), "")?.path).toBe("");
	});

	it("a message that answers nothing has no line", () => {
		expect(toAnswerLine(answering(undefined), threadPath)).toBeNull();
	});

	it("carries the note of an answer, to show under the choice (#406)", () => {
		const note = "Rename the flag to `cache_backend`.";
		expect(toAnswerLine(answering({ ...base, note }), threadPath)).toMatchObject({
			mode: "line",
			label: "B · Postgres",
			note,
		});
	});

	it("has no note for an answer by reply: the person's words are the body", () => {
		const line = toAnswerLine(
			answering({ ...base, kind: "text", answer: "Postgres", note: "ignored" }, "Postgres"),
			threadPath,
		);
		expect(line).toMatchObject({ mode: "reply", note: null });
	});
});
