import { useSelector } from "react-redux";
import {
	selectOlderThreadsCursor,
	selectThreadsInChannel,
	type ThreadSummary,
	type ThreadsRootState,
} from "@/features/channels";

/** A space's (channel's or direct conversation's) threads, latest activity first. */
export function useSpaceThreadsRepository(spaceId: string | null): readonly ThreadSummary[] {
	return useSelector((state: ThreadsRootState) => selectThreadsInChannel(state, spaceId));
}

/** The cursor for a space's next older page of threads: null when there are none, undefined before the first page. */
export function useOlderThreadsCursorRepository(spaceId: string | null): string | null | undefined {
	return useSelector((state: ThreadsRootState) => selectOlderThreadsCursor(state, spaceId));
}
