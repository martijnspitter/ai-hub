import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { ILinearAdapter } from "../../adapters/linear.adapter";
import {
	CreateThreadFromIssueCommand,
	createCreateThreadFromIssueHandler,
} from "../create-thread-from-issue.command";

const unused = () => Promise.reject(new Error("not used"));

describe("CreateThreadFromIssueCommand (#643)", () => {
	it("is a remote command", () => {
		expect(
			CreateThreadFromIssueCommand({ channelId: "spc_1", channelName: "dev", issue: "ENG-1" }),
		).toMatchObject({
			type: "create_thread_from_issue",
			kind: "remote",
		});
	});

	it("starts the thread through the adapter and resolves to its id, dispatching nothing", async () => {
		const calls: string[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: ILinearAdapter = {
			linkIssue: unused,
			unlinkIssue: unused,
			createThreadFromIssue: async (channelId, issue, key) => {
				calls.push(`${channelId} ${issue} ${key}`);
				return "msg_new";
			},
		};
		const value = await createCreateThreadFromIssueHandler(adapter)(
			withIdempotencyKey(
				CreateThreadFromIssueCommand({ channelId: "spc_1", channelName: "dev", issue: "ENG-9" }),
				"k3",
			),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(value).toBe("msg_new");
		expect(calls).toEqual(["spc_1 ENG-9 k3"]);
		expect(dispatched).toHaveLength(0);
	});
});
