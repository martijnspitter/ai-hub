import { describe, expect, it } from "vitest";
import { contextOf, defineAction } from "@/core/actions/action";
import { ActionRegistry } from "@/core/actions/action-registry";
import { ChangeDiffCommentCommand } from "../../commands/change-diff-comment.command";
import { toCommentContext } from "../../services/comment-context.mapper";
import { initialDiffComment } from "../../types/anchored-comments.types";
import { anchoredCommentActions } from "../anchored-comments.action";

// What the composer's send and the diff's close are, as far as keys go (their own tests are in their features).
const ChangeSend = () => ChangeDiffCommentCommand({ diffId: "x", change: { kind: "open" } });
const composerSend = defineAction({
	id: "message.send",
	group: "composer",
	label: "actions.message.send",
	where: "global",
	keybinding: "mod+enter",
	whileTyping: true,
	command: ({ data }) => (data.body ? ChangeSend() : null),
});
const diffClose = defineAction({
	id: "diff.close",
	group: "diff",
	label: "actions.diff.close",
	where: "diff",
	keybinding: "escape",
	command: ({ data }) => (data.closeHref ? ChangeSend() : null),
});

const action = (id: string) => {
	const found = anchoredCommentActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(`no action ${id}`);
	}
	return found;
};

const picked = toCommentContext("art_1", "msg_root", {
	...initialDiffComment,
	selection: { kind: "lines", path: "src/a.ts", hunk: "-1,5+1,6", side: "new", from: 12, to: 9 },
});
const writing = {
	...picked,
	commentOpen: "true",
	commentBody: "  Why no delay?  ",
};

describe("the comment actions", () => {
	it("belong to a diff, except asking about a search result, which applies anywhere", () => {
		expect(anchoredCommentActions.filter((a) => a.where !== "diff").map((a) => a.id)).toEqual([
			"search.askAgent",
		]);
	});

	it("ask your own agent about a search result's message, then open its thread", () => {
		const command = action("search.askAgent").command(
			contextOf({ messageId: "msg_9", path: "/channels/dev/threads/msg_1" }),
		);
		expect(command).toMatchObject({
			type: "ask_agent_about",
			payload: {
				subject: { kind: "message", messageId: "msg_9" },
				body: "",
				to: "me",
				threadPath: "/channels/dev/threads/msg_1",
			},
			meta: { thenOpen: true },
		});
		expect(action("search.askAgent").command(contextOf({}))).toBeNull();
	});

	it("`c` opens the box under what is picked, once, and does nothing without a pick", () => {
		expect(action("diff.comment").command(contextOf(picked))).toMatchObject({
			type: "change_diff_comment",
			payload: { diffId: "art_1", change: { kind: "open" } },
		});
		expect(action("diff.comment").command(contextOf(writing))).toBeNull();
		expect(action("diff.comment").command(contextOf({}))).toBeNull();
	});

	it("`⌘↵` asks your own agent about the range, words trimmed, in the thread of the diff", () => {
		expect(action("diff.askAgent").command(contextOf(writing))).toMatchObject({
			type: "ask_agent_about",
			payload: {
				subject: {
					kind: "diff",
					diffId: "art_1",
					path: "src/a.ts",
					side: "new",
					line: 9,
					endLine: 12,
				},
				body: "Why no delay?",
				to: "me",
				threadId: "msg_root",
			},
		});
	});

	it("asking needs no words, a plain comment does; neither runs without a box or while sending", () => {
		const empty = { ...writing, commentBody: "" };
		expect(action("diff.askAgent").command(contextOf(empty))).toMatchObject({
			payload: { body: "", to: "me" },
		});
		expect(action("diff.postComment").command(contextOf(empty))).toBeNull();
		expect(action("diff.postComment").command(contextOf(writing))).toMatchObject({
			payload: { to: "nobody", body: "Why no delay?" },
		});
		for (const id of ["diff.askAgent", "diff.postComment"]) {
			expect(action(id).command(contextOf(picked))).toBeNull();
			expect(action(id).command(contextOf({ ...writing, commentSending: "true" }))).toBeNull();
		}
	});

	it("asks about a hunk by its numbers", () => {
		const hunk = toCommentContext("art_1", "msg_root", {
			...initialDiffComment,
			open: true,
			selection: { kind: "hunk", path: "src/a.ts", hunk: "-14,9+14,17" },
		});
		expect(action("diff.askAgent").command(contextOf(hunk))).toMatchObject({
			payload: { subject: { kind: "diff", path: "src/a.ts", hunk: "-14,9+14,17" } },
		});
	});

	it("`Esc` gives the pick up, but not while it is sending", () => {
		expect(action("diff.cancelComment").command(contextOf(picked))).toMatchObject({
			payload: { change: { kind: "cancel" } },
		});
		expect(
			action("diff.cancelComment").command(contextOf({ ...writing, commentSending: "true" })),
		).toBeNull();
		expect(action("diff.cancelComment").command(contextOf({}))).toBeNull();
	});

	it("share `⌘↵` with the composer's send and `Esc` with closing the diff, and win them where they apply", () => {
		const registry = new ActionRegistry().register(
			diffClose,
			...anchoredCommentActions,
			composerSend,
		);
		const typing = {
			contexts: ["diff", "diff-comment-box"],
			data: {
				...writing,
				spaceId: "spc_dev",
				threadId: "msg_root",
				body: "Hello",
				authorId: "usr_a",
				closeHref: "/t",
			},
		};
		const sending = registry.resolve(["mod+enter"], typing, true);
		expect(sending.kind === "match" && sending.action.id).toBe("diff.askAgent");
		const leaving = registry.resolve(["escape"], typing, true);
		expect(leaving.kind === "match" && leaving.action.id).toBe("diff.cancelComment");

		// The focus is in the thread's composer, not in the box: `⌘↵` sends the message, `Esc` is not the box's, and an empty
		// box is not asked "Please explain this.".
		const elsewhere = {
			...typing,
			contexts: ["diff"],
			data: { ...typing.data, commentFocused: "false" },
		};
		const composer = registry.resolve(["mod+enter"], elsewhere, true);
		expect(composer.kind === "match" && composer.action.id).toBe("message.send");
		expect(registry.resolve(["escape"], elsewhere, true).kind).toBe("none");
		// Not typing (a line's button has the focus): the pick is still given up with `Esc`, and the box asked with `⌘↵`.
		const leavingPick = registry.resolve(["escape"], elsewhere, false);
		expect(leavingPick.kind === "match" && leavingPick.action.id).toBe("diff.cancelComment");

		// Nothing picked: the composer's send and the diff's close are what they were.
		const plain = {
			contexts: ["diff"],
			data: {
				spaceId: "spc_dev",
				threadId: "msg_root",
				body: "Hello",
				authorId: "usr_a",
				closeHref: "/t",
			},
		};
		const send = registry.resolve(["mod+enter"], plain, true);
		expect(send.kind === "match" && send.action.id).toBe("message.send");
		const close = registry.resolve(["escape"], plain, false);
		expect(close.kind === "match" && close.action.id).toBe("diff.close");
	});
});
