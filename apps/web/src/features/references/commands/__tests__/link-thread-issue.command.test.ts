import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { ILinearAdapter } from "../../adapters/linear.adapter";
import { createLinkThreadIssueHandler, LinkThreadIssueCommand } from "../link-thread-issue.command";

const unused = () => Promise.reject(new Error("not used"));

function adapter(calls: string[]): ILinearAdapter {
	return {
		linkIssue: async (threadId, issue, key) => void calls.push(`link ${threadId} ${issue} ${key}`),
		unlinkIssue: unused,
		createThreadFromIssue: unused,
	};
}

describe("link_thread_issue (#643)", () => {
	it("is a remote command", () => {
		const payload = { threadId: "msg_1", issue: "ENG-1" };
		expect(LinkThreadIssueCommand(payload)).toMatchObject({
			type: "link_thread_issue",
			kind: "remote",
		});
	});

	it("link calls the hub once and dispatches nothing: the Overview follows thread.linked_item_changed", async () => {
		const calls: string[] = [];
		const dispatched: UnknownAction[] = [];
		await createLinkThreadIssueHandler(adapter(calls))(
			withIdempotencyKey(LinkThreadIssueCommand({ threadId: "msg_1", issue: "ENG-1234" }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(calls).toEqual(["link msg_1 ENG-1234 k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
