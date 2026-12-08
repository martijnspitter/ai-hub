import { useSelector } from "react-redux";
import type { ThreadSummary } from "@/features/channels";
import {
	type ChannelThreadsRootState,
	selectChannelThreadsLoaded,
	selectHasUnknownListedThread,
	selectShownThreads,
} from "../store/channel-threads.slice";

/** The threads shown under each unfolded channel, by channel id (at most five each, newest first). */
export function useShownThreadsRepository(): Readonly<Record<string, readonly ThreadSummary[]>> {
	return useSelector((state: ChannelThreadsRootState) => selectShownThreads(state));
}

/** Whether the sidebar has read a channel's threads yet. */
export function useChannelThreadsLoadedRepository(channelId: string): boolean {
	return useSelector((state: ChannelThreadsRootState) =>
		selectChannelThreadsLoaded(state, channelId),
	);
}

/** Whether a thread the channel lists is not loaded: the list is read again to bring it. */
export function useHasUnknownListedThreadRepository(channelId: string): boolean {
	return useSelector((state: ChannelThreadsRootState) =>
		selectHasUnknownListedThread(state, channelId),
	);
}
