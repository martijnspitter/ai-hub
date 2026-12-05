import { useSelector } from "react-redux";
import { type ActivityRootState, selectThreadActivity } from "../store/activity.slice";
import type { AgentActivity } from "../types/activity.types";

const none: readonly AgentActivity[] = [];

/** What agents are doing in a thread now, oldest first; none when nobody is. */
export function useThreadActivityRepository(threadId: string): readonly AgentActivity[] {
	return useSelector((state: ActivityRootState) => selectThreadActivity(state, threadId) ?? none);
}
