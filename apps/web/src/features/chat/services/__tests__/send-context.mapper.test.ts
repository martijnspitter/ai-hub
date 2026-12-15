import { describe, expect, it } from "vitest";
import { knownSpaceIdOf, toSendContext } from "../send-context.mapper";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

describe("toSendContext", () => {
	it("flattens a message into the action context's data", () => {
		expect(
			toSendContext({
				kind: "direct",
				spaceId: "spc_dm",
				threadId: null,
				body: "Hi",
				author: anna,
			}),
		).toEqual({
			kind: "direct",
			spaceId: "spc_dm",
			threadId: "",
			body: "Hi",
			authorType: "user",
			authorId: "usr_anna",
			authorHandle: "anna",
			authorName: "Anna",
		});
	});

	it("carries the ask a reply answers (#271)", () => {
		expect(
			toSendContext({
				kind: "channel",
				spaceId: "spc_dev",
				threadId: "msg_root",
				body: "Thursday.",
				author: anna,
				answersAskId: "ask_1",
			}),
		).toMatchObject({ threadId: "msg_root", answersAskId: "ask_1" });
	});

	it("carries the first idempotency key of a retry", () => {
		expect(
			toSendContext({
				kind: "channel",
				spaceId: "spc_dev",
				threadId: "msg_root",
				body: "Hi",
				author: anna,
				clientId: "key-1",
			}),
		).toMatchObject({ threadId: "msg_root", clientId: "key-1" });
	});
});

describe("knownSpaceIdOf", () => {
	it("is the channel's or the direct conversation's id", () => {
		expect(knownSpaceIdOf({ kind: "channel", channelId: "spc_dev" })).toBe("spc_dev");
		expect(knownSpaceIdOf({ kind: "direct", conversationId: "cnv_1" })).toBe("cnv_1");
	});

	it("is the conversation with your agent once it exists, and nothing before its first message", () => {
		const self = { kind: "self", partnerHandle: "anna/agent" } as const;
		expect(knownSpaceIdOf({ ...self, conversationId: "cnv_me" })).toBe("cnv_me");
		expect(knownSpaceIdOf({ ...self, conversationId: null })).toBeNull();
		expect(knownSpaceIdOf({ ...self, conversationId: "" })).toBeNull();
	});
});
