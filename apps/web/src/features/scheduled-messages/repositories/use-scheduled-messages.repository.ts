import { useSelector } from "react-redux";
import {
	type ScheduledMessagesRootState,
	selectScheduledById,
	selectScheduledLoaded,
} from "../store/scheduled-messages.slice";
import type { ScheduledMessage } from "../types/scheduled-message.types";

/** Your pending scheduled messages (unordered), and whether the first read has answered. */
export function useScheduledMessagesRepository(): {
	readonly messages: readonly ScheduledMessage[];
	readonly loaded: boolean;
} {
	const byId = useSelector((state: ScheduledMessagesRootState) => selectScheduledById(state));
	const loaded = useSelector(selectScheduledLoaded);
	return { messages: Object.values(byId), loaded };
}
