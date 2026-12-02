import { useSelector } from "react-redux";
import { selectInboxItemIdsBySpace } from "../store/inbox.slice";

/** Open inbox item ids per space (channel or direct conversation): the unread markers. */
export function useUnreadRepository(): Readonly<Record<string, readonly string[]>> {
	return useSelector(selectInboxItemIdsBySpace);
}
