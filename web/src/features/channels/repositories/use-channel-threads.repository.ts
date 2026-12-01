import { useSelector } from "react-redux";
import { selectThreadsInChannel, type ThreadsRootState } from "../store/threads.slice";
import type { ThreadSummary } from "../types/channel.types";

/** A channel's threads, latest activity first; empty while the channel is unknown. */
export function useChannelThreadsRepository(channelId: string | null): readonly ThreadSummary[] {
	return useSelector((state: ThreadsRootState) => selectThreadsInChannel(state, channelId));
}
