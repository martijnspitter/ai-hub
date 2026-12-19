import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import type { DiffDocument } from "@/features/diff-code";
import {
	useDiffCommentRepository,
	useThreadMessagesRepository,
} from "../repositories/use-diff-comments.repository";
import { AnchoredCommentsServiceToken } from "../services/anchored-comments.service";
import { toCommentContext } from "../services/comment-context.mapper";
import { type DiffVersionLinks, toDiffCommentsViewModel } from "../services/comments.mapper";
import type { DiffCommentHandlers, DiffSelection } from "../types/anchored-comments.types";

/**
 * The comments of a diff on screen (#444): what the diff's thread says about its lines (placed under them, or listed as
 * outdated when they were made on another version whose line has changed), the box under the line being commented on,
 * and the actions that act on it (`c`, `⌘↵`, `Esc`) published with the place. Picking a line or a hunk and writing are
 * local changes; asking and commenting are the actions' `ask_agent_about`.
 */
export function useDiffComments(args: {
	scope: string;
	diffId: string;
	threadId: string;
	document: DiffDocument | undefined;
	links: DiffVersionLinks;
}) {
	const { scope, diffId, threadId, document, links } = args;
	const service = useInjected(AnchoredCommentsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const state = useDiffCommentRepository(diffId);
	const messages = useThreadMessagesRepository(threadId);

	const data = toCommentContext(diffId, threadId, state);
	const dataKey = JSON.stringify(data);
	// biome-ignore lint/correctness/useExhaustiveDependencies: `dataKey` stands for `data`
	useEffect(() => {
		// `diff-comment-box` is while the focus is in the box's field: the only place `⌘↵` and `Esc` are the box's while typing.
		const contexts = state.selection
			? state.boxFocused
				? ["diff", "diff-comment-box"]
				: ["diff"]
			: [];
		void actions.publish(scope, contexts, data);
	}, [actions, scope, dataKey]);

	const viewModel = toDiffCommentsViewModel({ diffId, document, messages, links, state });
	const handlers: DiffCommentHandlers = {
		onSelectLine: (path, hunk, ref, extend) =>
			void service.changeComment(diffId, { kind: "select", path, hunk, ref, extend }),
		onSelectHunk: (path, hunk) =>
			void service.changeComment(diffId, { kind: "selectHunk", path, hunk }),
		onChangeDraft: (draft) => void service.changeComment(diffId, { kind: "edit", draft }),
		onFocusBox: (focused) => void service.changeComment(diffId, { kind: "focus", focused }),
		onAsk: () => void actions.runById("diff.askAgent", contextOf(data)),
		onComment: () => void actions.runById("diff.postComment", contextOf(data)),
		onCancel: () => void actions.runById("diff.cancelComment", contextOf(data)),
	};
	const selection: DiffSelection | null = state.selection;
	return { viewModel, handlers, selection };
}
