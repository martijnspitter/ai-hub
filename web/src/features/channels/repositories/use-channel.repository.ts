import { useSelector } from "react-redux";
import { type ChannelsRootState, selectChannelByName } from "../store/channels.slice";
import type { Channel } from "../types/channel.types";

export function useChannelRepository(name: string): Channel | null {
	return useSelector((state: ChannelsRootState) => selectChannelByName(state, name));
}
