import { useSelector } from "react-redux";
import {
	type ScheduledCancellationsRootState,
	selectScheduledCancellation,
} from "../store/scheduled-cancellations.slice";
import type { ScheduledCancellation } from "../types/scheduled-message.types";

/** The cancel a Scheduled list (by view scope) is asking to confirm; null when there is none. */
export function useScheduledCancellationRepository(scope: string): ScheduledCancellation | null {
	return useSelector((state: ScheduledCancellationsRootState) =>
		selectScheduledCancellation(state, scope),
	);
}
