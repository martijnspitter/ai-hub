import { useSelector } from "react-redux";
import { type Message, type MessagesRootState, selectThreadMessages } from "@/features/channels";

/** The messages of a thread, oldest first, the root included: who asked the open question a reply would answer. */
export function useThreadMessagesRepository(threadId: string | null): readonly Message[] {
	return useSelector((state: MessagesRootState) => selectThreadMessages(state, threadId ?? ""));
}
