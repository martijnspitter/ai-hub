import { describe, expect, it } from "vitest";
import { completeMention, mentionQueryAt, splitMentions } from "../mentions";

describe("splitMentions", () => {
	it("finds people and agents, leaving punctuation and email addresses alone", () => {
		expect(splitMentions("Hi @anna/agent, ask @bob. Mail anna@acme.test")).toEqual([
			{ kind: "text", text: "Hi " },
			{ kind: "mention", handle: "anna/agent" },
			{ kind: "text", text: ", ask " },
			{ kind: "mention", handle: "bob" },
			{ kind: "text", text: ". Mail anna@acme.test" },
		]);
		expect(splitMentions("@anna")).toEqual([{ kind: "mention", handle: "anna" }]);
		expect(splitMentions("no mentions")).toEqual([{ kind: "text", text: "no mentions" }]);
	});
});

describe("mentionQueryAt / completeMention", () => {
	it("finds the mention being typed at the caret and completes it", () => {
		const text = "ask @an about it";
		const query = mentionQueryAt(text, 7);
		expect(query).toEqual({ start: 4, prefix: "an" });
		expect(completeMention(text, query ?? { start: 0, prefix: "" }, 7, "anna/agent")).toEqual({
			text: "ask @anna/agent  about it",
			caret: 16,
		});
	});

	it("only after a space, an opening bracket or at the start", () => {
		expect(mentionQueryAt("@", 1)).toEqual({ start: 0, prefix: "" });
		expect(mentionQueryAt("(@bob/a", 7)).toEqual({ start: 1, prefix: "bob/a" });
		expect(mentionQueryAt("anna@acme", 9)).toBeNull();
		expect(mentionQueryAt("@anna done", 10)).toBeNull();
	});
});
