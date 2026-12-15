import { useSelector } from "react-redux";
import { type Channel, type ChannelsRootState, selectChannelByName } from "@/features/channels";
import {
	type NewThreadRootState,
	selectNewThreadDraft,
	selectNewThreadMe,
} from "../store/new-thread.slice";
import type { NewThreadDraft, NewThreadMe } from "../types/new-thread.types";

/** What is typed into the New thread form of this channel, and whether it is open. */
export function useNewThreadDraftRepository(channel: string): NewThreadDraft {
	return useSelector((state: NewThreadRootState) => selectNewThreadDraft(state, channel));
}

/** You and your agent (null before the bootstrap). */
export function useNewThreadMeRepository(): NewThreadMe | null {
	return useSelector(selectNewThreadMe);
}

/** The channel by its name: where the thread starts, and the repo it follows. */
export function useNewThreadChannelRepository(name: string): Channel | null {
	return useSelector((state: ChannelsRootState) => selectChannelByName(state, name));
}
