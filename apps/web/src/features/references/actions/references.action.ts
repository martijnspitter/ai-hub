import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { withThenOpen } from "@/core/commands/then-open";
import { CreateThreadFromIssueCommand } from "../commands/create-thread-from-issue.command";
import { LinkThreadIssueCommand } from "../commands/link-thread-issue.command";
import { UnlinkThreadIssueCommand } from "../commands/unlink-thread-issue.command";

/**
 * Linear issues in a thread (#643, ADR-0037 decision 10). The chat publishes `threadId` while a thread is open and a
 * channel's thread list `channelId`. Every one of them needs `linearConnected`, which the chat (and the Overview) publish only
 * when the org has connected Linear: a hub without it shows nothing of Linear (ADR-0037 decision 15).
 *
 * - `references.chooseLink` ("Link a Linear issue…", the thread's header and `⌘K`) opens the command centre in
 *   `references.linkIssue`, where a pasted key or URL is one row; `↵` runs `references.link` (`threadId`, `issue`).
 * - `references.unlink` (`threadId`, `issue`) is "Unlink" on an Overview item.
 * - `references.chooseCreateThread` ("Start a thread from a Linear issue…") opens `references.createThread`; `↵` runs
 *   `references.createThread` (`channelId`, `channelName`, `issue`), which opens the new thread. The hub decides who may link.
 */
export const referencesActions = [
	defineAction({
		id: "references.chooseLink",
		group: "thread",
		label: "actions.references.chooseLink",
		where: "thread",
		command: ({ data }) =>
			data.threadId && data.linearConnected
				? OpenCommandViewCommand({ view: "references.linkIssue" })
				: null,
	}),
	defineAction({
		id: "references.link",
		group: "thread",
		label: "actions.references.link",
		where: "global",
		command: ({ data }) =>
			data.threadId && data.issue && data.linearConnected
				? LinkThreadIssueCommand({ threadId: data.threadId, issue: data.issue })
				: null,
	}),
	defineAction({
		id: "references.unlink",
		group: "thread",
		label: "actions.references.unlink",
		where: "global",
		command: ({ data }) =>
			data.threadId && data.issue && data.linearConnected
				? UnlinkThreadIssueCommand({ threadId: data.threadId, issue: data.issue })
				: null,
	}),
	defineAction({
		id: "references.chooseCreateThread",
		group: "channel",
		label: "actions.references.chooseCreateThread",
		where: "channel",
		command: ({ data }) =>
			data.channelId && data.channelName && data.linearConnected
				? OpenCommandViewCommand({ view: "references.createThread" })
				: null,
	}),
	defineAction({
		id: "references.createThread",
		group: "channel",
		label: "actions.references.createThread",
		where: "global",
		command: ({ data }) =>
			data.channelId && data.channelName && data.issue && data.linearConnected
				? withThenOpen(
						CreateThreadFromIssueCommand({
							channelId: data.channelId,
							channelName: data.channelName,
							issue: data.issue,
						}),
					)
				: null,
	}),
];
