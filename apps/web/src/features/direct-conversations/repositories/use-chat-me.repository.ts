import { useSelector } from "react-redux";
import { selectChatMe } from "../store/conversations.slice";
import type { ChatMe } from "../types/direct-conversation.types";

/** Who you are and act as, and your agent. Null before bootstrap. */
export function useChatMeRepository(): ChatMe | null {
	return useSelector(selectChatMe);
}
