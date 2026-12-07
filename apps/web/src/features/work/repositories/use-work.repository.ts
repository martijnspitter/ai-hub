import { useSelector } from "react-redux";
import {
	selectStopConfirmation,
	selectWorkChanges,
	selectWorkStatus,
	type WorkRootState,
} from "../store/work.slice";
import type { StopConfirmation, WorkStatus } from "../types/work.types";

/** The work in progress as last read; null before the first read. */
export function useWorkStatusRepository(): WorkStatus | null {
	return useSelector((state: WorkRootState) => selectWorkStatus(state));
}

/** How many events changed the work: when it changes, the overview is read again. */
export function useWorkChangesRepository(): number {
	return useSelector((state: WorkRootState) => selectWorkChanges(state));
}

/** The stop that waits for its confirmation; null when none does. */
export function useStopConfirmationRepository(): StopConfirmation | null {
	return useSelector(selectStopConfirmation);
}
