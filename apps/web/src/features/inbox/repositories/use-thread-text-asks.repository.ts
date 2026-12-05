import { useSelector } from "react-redux";
import { type InboxRootState, selectOpenTextAsksByThread } from "../store/inbox.slice";
import type { ThreadTextAsk } from "../types/inbox.types";

const none: readonly ThreadTextAsk[] = [];

/** The open text asks for you in a thread, newest first: a reply there answers the first (#271). */
export function useThreadTextAsksRepository(threadId: string | null): readonly ThreadTextAsk[] {
	return useSelector((state: InboxRootState) =>
		threadId ? (selectOpenTextAsksByThread(state)[threadId] ?? none) : none,
	);
}
