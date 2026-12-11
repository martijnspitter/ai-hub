import { useSelector } from "react-redux";
import {
	selectOverviewRevision,
	selectThreadOverview,
	type ThreadOverviewRootState,
} from "../store/thread-overview.slice";
import type { ThreadOverview } from "../types/overview.types";

/** What the hub last said about the thread; undefined until the first read answered. */
export function useThreadOverviewRepository(threadId: string): ThreadOverview | undefined {
	return useSelector((state: ThreadOverviewRootState) => selectThreadOverview(state, threadId));
}

/** How many events may have changed the thread's overview; the panel reads again when it moves. */
export function useOverviewRevisionRepository(threadId: string): number {
	return useSelector((state: ThreadOverviewRootState) => selectOverviewRevision(state, threadId));
}
