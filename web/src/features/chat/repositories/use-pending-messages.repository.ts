import { createSelector } from "@reduxjs/toolkit";
import { useSelector } from "react-redux";
import { type MessagesRootState, selectMessage } from "@/features/channels";
import {
	type PendingMessagesRootState,
	selectPendingMessages,
} from "../store/pending-messages.slice";
import type { PendingMessage } from "../types/chat.types";

type State = PendingMessagesRootState & MessagesRootState;

// A pending message whose real message already arrived (the event overtook the POST's answer) is hidden.
const selectUnconfirmed = createSelector(
	[selectPendingMessages, (state: State) => state.messages],
	(pending, messages) =>
		pending.filter(
			(message) => !message.messageId || !selectMessage({ messages }, message.messageId),
		),
);

/** Messages on their way in a space, oldest first. */
export function usePendingMessagesRepository(spaceId: string | null): readonly PendingMessage[] {
	const all = useSelector(selectUnconfirmed);
	return all.filter((message) => message.spaceId === spaceId);
}
