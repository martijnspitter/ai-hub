import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IPullRequestDiffsAdapter } from "../../adapters/pull-request-diffs.adapter";
import {
	createGetPullRequestDiffHandler,
	GetPullRequestDiffCommand,
} from "../get-pull-request-diff.command";

const payload = {
	threadId: "msg_1",
	link: "acme/web-app#812",
	threadPath: "/channels/dev/threads/msg_1",
	narrow: false,
};

function adapter(calls: string[]): IPullRequestDiffsAdapter {
	return {
		getPullRequestDiff: async (threadId, link, key) => {
			calls.push(`${threadId} ${link} ${key}`);
			return "art_9";
		},
		getCommitDiff: async () => {
			throw new Error("a pull request is not a commit");
		},
	};
}

describe("get_pull_request_diff (#445)", () => {
	it("is a remote command", () => {
		expect(GetPullRequestDiffCommand(payload)).toMatchObject({
			type: "get_pull_request_diff",
			kind: "remote",
		});
	});

	it("asks the hub once and resolves to the diff's id, dispatching nothing: the diff view reads the artifact itself", async () => {
		const calls: string[] = [];
		const dispatched: UnknownAction[] = [];
		const id = await createGetPullRequestDiffHandler(adapter(calls))(
			withIdempotencyKey(GetPullRequestDiffCommand(payload), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(id).toBe("art_9");
		expect(calls).toEqual(["msg_1 acme/web-app#812 k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
