import { useSelector } from "react-redux";
import { type ScheduleDraftsRootState, selectScheduleDraft } from "../store/schedule-drafts.slice";
import type { ScheduleDraft } from "../types/scheduled-message.types";

/** What is chosen in the time picker of a view scope, and whether it is open. */
export function useScheduleDraftRepository(scope: string): ScheduleDraft {
	return useSelector((state: ScheduleDraftsRootState) => selectScheduleDraft(state, scope));
}
