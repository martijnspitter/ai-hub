import { useSelector } from "react-redux";
import { selectWorkChanges, selectWorkStatus, type WorkRootState } from "../store/work.slice";
import type { WorkStatus } from "../types/work.types";

/** The work in progress as last read; null before the first read. */
export function useWorkStatusRepository(): WorkStatus | null {
	return useSelector((state: WorkRootState) => selectWorkStatus(state));
}

/** How many events changed the work: when it changes, the overview is read again. */
export function useWorkChangesRepository(): number {
	return useSelector((state: WorkRootState) => selectWorkChanges(state));
}
