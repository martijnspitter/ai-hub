import { useSelector } from "react-redux";
import {
	type Channel,
	type ChannelsRootState,
	selectChannelByName,
	selectChannels,
} from "@/features/channels";

/** Every channel, by name. */
export function useChatChannelsRepository(): readonly Channel[] {
	return useSelector(selectChannels);
}

export function useChatChannelRepository(name: string | null): Channel | null {
	return useSelector((state: ChannelsRootState) =>
		name ? selectChannelByName(state, name) : null,
	);
}
