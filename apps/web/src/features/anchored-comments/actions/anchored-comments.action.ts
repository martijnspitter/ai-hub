import type { ActionContext } from "@/core/actions/action";
import { defineAction } from "@/core/actions/action";
import { withThenOpen } from "@/core/commands/then-open";
import { AskAgentAboutCommand } from "../commands/ask-agent-about.command";
import { ChangeDiffCommentCommand } from "../commands/change-diff-comment.command";

/** The place the comment context names (`toCommentContext`) as the subject of the question, or null without one. */
function subjectOf(data: ActionContext["data"]) {
	const { diffId, commentPath: path, commentHunk: hunk, commentSide: side } = data;
	if (!diffId || !path) {
		return null;
	}
	if (hunk) {
		return { kind: "diff", diffId, path, hunk } as const;
	}
	if (side !== "old" && side !== "new") {
		return null;
	}
	return {
		kind: "diff",
		diffId,
		path,
		side,
		line: Number(data.commentLine),
		endLine: Number(data.commentEndLine),
	} as const;
}

/** Posts what is in the open box: to your own agent, or as a plain comment that wakes nobody. */
function ask(data: ActionContext["data"], to: "me" | "nobody") {
	const subject = subjectOf(data);
	const body = (data.commentBody ?? "").trim();
	if (
		!subject ||
		data.commentOpen !== "true" ||
		data.commentSending === "true" ||
		(to === "nobody" && body === "")
	) {
		return null;
	}
	return AskAgentAboutCommand({
		subject,
		body,
		to,
		...(data.commentThreadId ? { threadId: data.commentThreadId } : {}),
	});
}

/**
 * Commenting in a diff (#444, docs/design/diff-view.md §5/§6). A diff with a place picked (a line, a range or a hunk)
 * publishes the context `diff` with `diffId`, `commentSelected`, `commentOpen`, `commentBody`, `commentThreadId` and the
 * place (`toCommentContext`). `⌘↵` is the composer's send everywhere, so it overrides `message.send` while a box is open
 * under a line; `Esc` overrides `diff.close` while a place is picked.
 * Typing in a field is the box's only while the focus is in it (`commentFocused`, the context `diff-comment-box`).
 */
export const anchoredCommentActions = [
	defineAction({
		id: "diff.comment",
		group: "diff",
		label: "actions.diff.comment",
		where: "diff",
		keybinding: "c",
		command: ({ data }) =>
			data.commentSelected === "true" && data.commentOpen !== "true" && data.diffId
				? ChangeDiffCommentCommand({ diffId: data.diffId, change: { kind: "open" } })
				: null,
	}),
	defineAction({
		id: "diff.askAgent",
		group: "diff",
		label: "actions.diff.askAgent",
		where: "diff",
		keybinding: "mod+enter",
		// While typing, only in the box's own field: in the thread's composer `⌘↵` sends its message.
		whileTyping: "diff-comment-box",
		overrides: "message.send",
		command: ({ data }) => ask(data, "me"),
	}),
	defineAction({
		id: "diff.postComment",
		group: "diff",
		label: "actions.diff.postComment",
		where: "diff",
		// No keys of its own: `⌘↵` asks your agent, and the button and `⌘K` comment without asking.
		command: ({ data }) => ask(data, "nobody"),
	}),
	defineAction({
		id: "diff.cancelComment",
		group: "diff",
		label: "actions.diff.cancelComment",
		where: "diff",
		keybinding: "escape",
		// While typing, only in the box's own field: in the thread's composer `Esc` is not a diff's.
		whileTyping: "diff-comment-box",
		overrides: "diff.close",
		command: ({ data }) =>
			data.commentSelected === "true" && data.commentSending !== "true" && data.diffId
				? ChangeDiffCommentCommand({ diffId: data.diffId, change: { kind: "cancel" } })
				: null,
	}),
	// "Ask my agent about this" on a search result (#444): `messageId` is the message that matched, `path` its thread, which
	// opens once the question is posted. It asks your own agent to explain the message: the same command a diff line uses.
	defineAction({
		id: "search.askAgent",
		group: "navigation",
		label: "actions.search.askAgent",
		where: "global",
		command: ({ data }) =>
			data.messageId
				? withThenOpen(
						AskAgentAboutCommand({
							subject: { kind: "message", messageId: data.messageId },
							body: "",
							to: "me",
							...(data.path ? { threadPath: data.path } : {}),
						}),
					)
				: null,
	}),
];
