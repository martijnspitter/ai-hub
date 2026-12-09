import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { ILinearAdapter } from "../../adapters/linear.adapter";
import {
	createUnlinkThreadIssueHandler,
	UnlinkThreadIssueCommand,
} from "../unlink-thread-issue.command";

const unused = () => Promise.reject(new Error("not used"));

describe("unlink_thread_issue (#643)", () => {
	it("is a remote command", () => {
		expect(UnlinkThreadIssueCommand({ threadId: "msg_1", issue: "ENG-1" })).toMatchObject({
			type: "unlink_thread_issue",
			kind: "remote",
		});
	});

	it("unlink calls the hub once and dispatches nothing: the Overview follows thread.issue_unlinked", async () => {
		const calls: string[] = [];
		const adapter: ILinearAdapter = {
			linkIssue: unused,
			unlinkIssue: async (threadId, issue, key) =>
				void calls.push(`unlink ${threadId} ${issue} ${key}`),
			createThreadFromIssue: unused,
		};
		const dispatched: UnknownAction[] = [];
		await createUnlinkThreadIssueHandler(adapter)(
			withIdempotencyKey(UnlinkThreadIssueCommand({ threadId: "msg_1", issue: "ENG-1234" }), "k2"),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(calls).toEqual(["unlink msg_1 ENG-1234 k2"]);
		expect(dispatched).toHaveLength(0);
	});
});
