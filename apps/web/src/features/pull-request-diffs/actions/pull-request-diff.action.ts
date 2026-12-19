import { defineAction } from "@/core/actions/action";
import { withThenOpen } from "@/core/commands/then-open";
import { GetPullRequestDiffCommand } from "../commands/get-pull-request-diff.command";

/**
 * A pull request's tag (in a message, the Overview, an event line, a command result) under the pointer or with focus
 * publishes the context `pull-request` (`threadId`, `link`, `threadPath`, `narrow`). `pullRequest.viewDiff` ("View diff":
 * the tag's button and `⌘K`) asks the hub for the diff of that pull request (#445), read from the GitHub connection the
 * first time, and opens what it returns: in the panel beside the thread, on its own page on a phone (`narrow` is "true").
 */
export const pullRequestDiffActions = [
	defineAction({
		id: "pullRequest.viewDiff",
		group: "diff",
		label: "actions.pullRequest.viewDiff",
		where: "pull-request",
		command: ({ data }) =>
			data.threadId && data.link
				? withThenOpen(
						GetPullRequestDiffCommand({
							threadId: data.threadId,
							link: data.link,
							threadPath: data.threadPath ?? "",
							narrow: data.narrow === "true",
						}),
					)
				: null,
	}),
];
