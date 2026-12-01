import { useSelector } from "react-redux";
import {
	selectThreadsInChannel,
	type ThreadSummary,
	type ThreadsRootState,
} from "@/features/channels";

/** A space's (channel's or direct conversation's) threads, latest activity first. */
export function useSpaceThreadsRepository(spaceId: string | null): readonly ThreadSummary[] {
	return useSelector((state: ThreadsRootState) => selectThreadsInChannel(state, spaceId));
}
