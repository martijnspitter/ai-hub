import { useSelector } from "react-redux";
import { selectThreads } from "../store/threads.slice";
import type { ThreadSummary } from "../types/channel.types";

/** Every thread known to the app, latest activity first (channels and direct conversations alike). */
export function useThreadsRepository(): readonly ThreadSummary[] {
	return useSelector(selectThreads);
}
