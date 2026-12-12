import { describe, expect, it } from "vitest";
import { completeMention, mentionQueryAt, slashQueryAt, splitMentions } from "../mentions";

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
		expect(query).toEqual({ start: 4, prefix: "an", trigger: "@" });
		expect(
			completeMention(text, query ?? { start: 0, prefix: "", trigger: "@" }, 7, "anna/agent"),
		).toEqual({
			text: "ask @anna/agent  about it",
			caret: 16,
		});
	});

	it("only after a space, an opening bracket or at the start", () => {
		expect(mentionQueryAt("@", 1)).toEqual({ start: 0, prefix: "", trigger: "@" });
		expect(mentionQueryAt("(@bob/a", 7)).toEqual({ start: 1, prefix: "bob/a", trigger: "@" });
		expect(mentionQueryAt("anna@acme", 9)).toBeNull();
		expect(mentionQueryAt("@anna done", 10)).toBeNull();
	});
});

describe("slashQueryAt (#668)", () => {
	it("finds a command being typed at the start of the text", () => {
		expect(slashQueryAt("/", 1)).toEqual({ start: 0, prefix: "", trigger: "/" });
		expect(slashQueryAt("/ga", 3)).toEqual({ start: 0, prefix: "ga", trigger: "/" });
		expect(slashQueryAt("/acme/ga", 8)).toEqual({ start: 0, prefix: "acme/ga", trigger: "/" });
	});

	it("is none once the id is complete, mid-text, or after other text", () => {
		expect(slashQueryAt("/gate 430", 9)).toBeNull();
		expect(slashQueryAt("see /gate", 9)).toBeNull();
		expect(slashQueryAt("/gate ", 6)).toBeNull();
	});

	it("completes with the slash and a space", () => {
		const query = slashQueryAt("/ga", 3);
		expect(
			completeMention("/ga", query ?? { start: 0, prefix: "", trigger: "/" }, 3, "gate"),
		).toEqual({
			text: "/gate ",
			caret: 6,
		});
	});
});
