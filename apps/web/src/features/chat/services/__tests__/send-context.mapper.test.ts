import { describe, expect, it } from "vitest";
import { toSendContext } from "../send-context.mapper";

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
