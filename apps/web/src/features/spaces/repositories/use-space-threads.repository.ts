import { useSelector } from "react-redux";
import {
	selectArchivedThreadsInChannel,
	selectLiveThreadsInChannel,
	selectOlderThreadsCursor,
	type ThreadSummary,
	type ThreadsRootState,
} from "@/features/channels";

/** A space's (channel's or direct conversation's) threads that are not archived, latest activity first. */
export function useSpaceThreadsRepository(spaceId: string | null): readonly ThreadSummary[] {
	return useSelector((state: ThreadsRootState) => selectLiveThreadsInChannel(state, spaceId));
}

/** A space's archived threads (#287), latest activity first: what the channel's "Archived" filter lists. */
export function useArchivedThreadsRepository(spaceId: string | null): readonly ThreadSummary[] {
	return useSelector((state: ThreadsRootState) => selectArchivedThreadsInChannel(state, spaceId));
}

/** The cursor for a space's next older page of threads: null when there are none, undefined before the first page. */
export function useOlderThreadsCursorRepository(spaceId: string | null): string | null | undefined {
	return useSelector((state: ThreadsRootState) => selectOlderThreadsCursor(state, spaceId));
}
