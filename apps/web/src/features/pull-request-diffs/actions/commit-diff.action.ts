import { defineAction } from "@/core/actions/action";
import { withThenOpen } from "@/core/commands/then-open";
import { GetCommitDiffCommand } from "../commands/get-commit-diff.command";

/**
 * A commit's tag (in a message or the Overview) under the pointer or with focus publishes the context `commit`
 * (`threadId`, `link`, `threadPath`, `narrow`). `commit.viewDiff` ("View diff": the tag's button and `⌘K`) asks the hub
 * for the diff of that commit (#850), read from the GitHub connection the first time, and opens what it returns: in the
 * panel beside the thread, on its own page on a phone (`narrow` is "true"). A commit has one version: nothing to switch
 * or compare.
 */
export const commitDiffActions = [
	defineAction({
		id: "commit.viewDiff",
		group: "diff",
		label: "actions.commit.viewDiff",
		where: "commit",
		command: ({ data }) =>
			data.threadId && data.link
				? withThenOpen(
						GetCommitDiffCommand({
							threadId: data.threadId,
							link: data.link,
							threadPath: data.threadPath ?? "",
							narrow: data.narrow === "true",
						}),
					)
				: null,
	}),
];
