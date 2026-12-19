import { useSelector } from "react-redux";
import type { Message } from "@/features/channels";
import { type MessagesRootState, selectThreadMessages } from "@/features/channels";
import { type DiffCommentsRootState, selectDiffComment } from "../store/diff-comments.slice";
import type { DiffCommentState } from "../types/anchored-comments.types";

/** What a person has done towards a comment on one diff in this browser. */
export function useDiffCommentRepository(diffId: string): DiffCommentState {
	return useSelector((state: DiffCommentsRootState) => selectDiffComment(state, diffId));
}

/** A thread's messages, oldest first: the comments on its diffs are among them. */
export function useThreadMessagesRepository(threadId: string): readonly Message[] {
	return useSelector((state: MessagesRootState) => selectThreadMessages(state, threadId));
}
