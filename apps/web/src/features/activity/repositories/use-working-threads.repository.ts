import { useSelector } from "react-redux";
import { type ActivityRootState, selectWorkingThreads } from "../store/activity.slice";

/** The threads where an agent is starting or working now, by thread id. */
export function useWorkingThreadsRepository(): Readonly<Record<string, true>> {
	return useSelector((state: ActivityRootState) => selectWorkingThreads(state));
}
