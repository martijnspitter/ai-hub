import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IAnchoredCommentsAdapter } from "../../adapters/anchored-comments.adapter";
import { diffCommentSending } from "../../store/diff-comments.slice";
import type { AskAgentAboutInput } from "../../types/anchored-comments.types";
import { AskAgentAboutCommand, createAskAgentAboutHandler } from "../ask-agent-about.command";

const onDiff: AskAgentAboutInput = {
	subject: { kind: "diff", diffId: "art_1", path: "a.ts", side: "new", line: 9, endLine: 9 },
	body: "Why?",
	to: "me",
};
const onMessage: AskAgentAboutInput = {
	subject: { kind: "message", messageId: "msg_1" },
	body: "",
	to: "me",
};

function run(input: AskAgentAboutInput) {
	const calls: unknown[][] = [];
	const adapter: IAnchoredCommentsAdapter = {
		askAgentAbout: async (...args) => {
			calls.push(args);
			return "msg_new";
		},
	};
	const dispatched: UnknownAction[] = [];
	const result = createAskAgentAboutHandler(adapter)(
		withIdempotencyKey(AskAgentAboutCommand(input), "key-1"),
		{ dispatch: (action) => dispatched.push(action) },
	);
	return { result, calls, dispatched };
}

describe("AskAgentAboutCommand handler", () => {
	it("is the remote ask_agent_about command", () => {
		expect(AskAgentAboutCommand(onDiff)).toMatchObject({ type: "ask_agent_about", kind: "remote" });
	});

	it("about a line of a diff: shows the box sending (one dispatch), posts with the key and resolves to the id", async () => {
		const { result, calls, dispatched } = run(onDiff);
		await expect(result).resolves.toBe("msg_new");
		expect(calls).toEqual([[onDiff, "key-1"]]);
		expect(dispatched).toEqual([diffCommentSending({ diffId: "art_1" })]);
	});

	it("about a message: nothing to show, so no dispatch", async () => {
		const { result, dispatched } = run(onMessage);
		await expect(result).resolves.toBe("msg_new");
		expect(dispatched).toEqual([]);
	});
});
