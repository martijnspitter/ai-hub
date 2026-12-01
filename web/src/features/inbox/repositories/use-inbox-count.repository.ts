import { useSelector } from "react-redux";
import { selectInboxCount } from "../store/inbox.slice";

/** How many inbox items need you. */
export function useInboxCountRepository(): number {
	return useSelector(selectInboxCount);
}
