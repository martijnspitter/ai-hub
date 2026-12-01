import { translate } from "@/core/i18n/translate";
import { useChannelsRepository } from "../repositories/use-channels.repository";

export interface ChannelListItemViewModel {
	readonly id: string;
	readonly label: string;
	readonly topic: string;
}

/** The channels this client has seen on the event stream, live. */
export function useChannelList() {
	const channels = useChannelsRepository();
	const items: readonly ChannelListItemViewModel[] = channels.map((channel) => ({
		id: channel.id,
		label: translate("channels.name", { name: channel.name }),
		topic: channel.topic,
	}));
	return { viewModel: { items, isEmpty: items.length === 0 }, handlers: {} };
}
