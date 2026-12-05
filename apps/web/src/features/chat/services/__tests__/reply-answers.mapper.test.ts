import { describe, expect, it } from "vitest";
import { answersAskIdOf, toReplyAnswers } from "../reply-answers.mapper";

const asks = [
	{ askId: "ask_new", messageId: "msg_new" },
	{ askId: "ask_old", messageId: "msg_old" },
] as const;

describe("answersAskIdOf", () => {
	it("a reply answers the newest open text ask", () => {
		expect(answersAskIdOf(asks, false)).toBe("ask_new");
	});

	it("not when the draft says reply without answering, or when none is open", () => {
		expect(answersAskIdOf(asks, true)).toBeUndefined();
		expect(answersAskIdOf([], false)).toBeUndefined();
	});
});

describe("toReplyAnswers", () => {
	it("says whose question the reply answers and offers to reply without answering", () => {
		expect(toReplyAnswers(asks, "Bob", false)).toEqual({
			line: "Your reply answers Bob's question.",
			toggleLabel: "Reply without answering",
		});
	});

	it("says so when it won't, and offers to answer again", () => {
		expect(toReplyAnswers(asks, "Bob", true)).toEqual({
			line: "This reply won't answer Bob's question.",
			toggleLabel: "Answer with this reply",
		});
	});

	it("still says it when the question isn't loaded yet", () => {
		expect(toReplyAnswers(asks, null, false)?.line).toBe("Your reply answers a question for you.");
	});

	it("says nothing without an open text ask", () => {
		expect(toReplyAnswers([], "Bob", false)).toBeNull();
	});
});
