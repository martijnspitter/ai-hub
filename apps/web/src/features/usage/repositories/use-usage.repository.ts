import { useSelector } from "react-redux";
import { selectUsage, selectUsageChanges, type UsageRootState } from "../store/usage.slice";
import type { Usage } from "../types/usage.types";

/** What your agent used, as last read; null until read. */
export function useUsageRepository(): Usage | null {
	return useSelector((state: UsageRootState) => selectUsage(state));
}

/** How many events changed the usage: when it changes, the views that read it read it again. */
export function useUsageChangesRepository(): number {
	return useSelector(selectUsageChanges);
}
