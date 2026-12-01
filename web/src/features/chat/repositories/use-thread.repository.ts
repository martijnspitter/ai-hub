import { useSelector } from "react-redux";
import {
	type Message,
	type MessagesRootState,
	selectThread,
	selectThreadMessages,
	type ThreadSummary,
	type ThreadsRootState,
} from "@/features/channels";

export interface ThreadRecord {
	readonly thread: ThreadSummary | null;
	/** Oldest first, the root included. */
	readonly messages: readonly Message[];
}

export function useThreadRepository(threadId: string | null): ThreadRecord {
	const thread = useSelector((state: ThreadsRootState) =>
		threadId ? selectThread(state, threadId) : null,
	);
	const messages = useSelector((state: MessagesRootState) =>
		selectThreadMessages(state, threadId ?? ""),
	);
	return { thread, messages };
}
