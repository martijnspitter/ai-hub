import { useSelector } from "react-redux";
import {
	type Message,
	type MessagesRootState,
	selectMessage,
	selectThreadMessages,
} from "@/features/channels";

/** The message by id, as the messages projection holds it; null when it isn't loaded. */
export function useMessageRepository(messageId: string): Message | null {
	return useSelector((state: MessagesRootState) => selectMessage(state, messageId)) ?? null;
}

/** A thread's messages, oldest first ("" for no thread: none). */
export function useThreadMessagesRepository(threadId: string): readonly Message[] {
	return useSelector((state: MessagesRootState) => selectThreadMessages(state, threadId));
}
