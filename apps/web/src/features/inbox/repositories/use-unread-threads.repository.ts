import { useSelector } from "react-redux";
import { selectInboxItemCountByThread } from "../store/inbox.slice";

/** How many open inbox items each thread has: the unread markers of a thread list. */
export function useUnreadThreadsRepository(): Readonly<Record<string, number>> {
	return useSelector(selectInboxItemCountByThread);
}
