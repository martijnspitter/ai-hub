import { useSelector } from "react-redux";
import {
	selectActivityLimit,
	selectOverviewRevision,
	selectThreadOverview,
	type ThreadOverviewRootState,
} from "../store/thread-overview.slice";
import type { ThreadOverview } from "../types/overview.types";

/** What the hub last said about the thread; undefined until the first read answered. */
export function useThreadOverviewRepository(threadId: string): ThreadOverview | undefined {
	return useSelector((state: ThreadOverviewRootState) => selectThreadOverview(state, threadId));
}

/** How many activity entries the panel asks for. */
export function useActivityLimitRepository(threadId: string): number {
	return useSelector((state: ThreadOverviewRootState) => selectActivityLimit(state, threadId));
}

/** How many events may have changed the thread's overview; the panel reads again when it moves. */
export function useOverviewRevisionRepository(threadId: string): number {
	return useSelector((state: ThreadOverviewRootState) => selectOverviewRevision(state, threadId));
}
