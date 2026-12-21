import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IPullRequestDiffsAdapter } from "../../adapters/pull-request-diffs.adapter";
import { createGetCommitDiffHandler, GetCommitDiffCommand } from "../get-commit-diff.command";

const payload = {
	threadId: "msg_1",
	link: "acme/web-app@4e1c9d2",
	threadPath: "/channels/dev/threads/msg_1",
	narrow: false,
};

function adapter(calls: string[]): IPullRequestDiffsAdapter {
	return {
		getPullRequestDiff: async () => {
			throw new Error("a commit is not a pull request");
		},
		getCommitDiff: async (threadId, link, key) => {
			calls.push(`${threadId} ${link} ${key}`);
			return "art_9";
		},
	};
}

describe("get_commit_diff (#850)", () => {
	it("is a remote command", () => {
		expect(GetCommitDiffCommand(payload)).toMatchObject({
			type: "get_commit_diff",
			kind: "remote",
		});
	});

	it("asks the hub once and resolves to the diff's id, dispatching nothing: the diff view reads the artifact itself", async () => {
		const calls: string[] = [];
		const dispatched: UnknownAction[] = [];
		const id = await createGetCommitDiffHandler(adapter(calls))(
			withIdempotencyKey(GetCommitDiffCommand(payload), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(id).toBe("art_9");
		expect(calls).toEqual(["msg_1 acme/web-app@4e1c9d2 k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
