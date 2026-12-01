import { useSelector } from "react-redux";
import { type MessagesRootState, selectThreadMessages } from "../store/messages.slice";
import { selectThread, type ThreadsRootState } from "../store/threads.slice";
import type { Message, ThreadSummary } from "../types/channel.types";

export interface ThreadRecord {
	readonly thread: ThreadSummary | null;
	/** Oldest first. */
	readonly messages: readonly Message[];
}

export function useThreadRepository(threadId: string): ThreadRecord {
	const thread = useSelector((state: ThreadsRootState) => selectThread(state, threadId));
	const messages = useSelector((state: MessagesRootState) => selectThreadMessages(state, threadId));
	return { thread, messages };
}
