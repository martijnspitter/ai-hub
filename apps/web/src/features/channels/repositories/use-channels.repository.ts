import { useSelector } from "react-redux";
import { selectChannels } from "../store/channels.slice";
import type { Channel } from "../types/channel.types";

export function useChannelsRepository(): readonly Channel[] {
	return useSelector(selectChannels);
}
