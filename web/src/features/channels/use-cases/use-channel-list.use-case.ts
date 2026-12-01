import { useCallback } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useChannelsRepository } from "../repositories/use-channels.repository";
import { ChannelsServiceToken } from "../services/channels.service";
import { useLoad } from "@/core/use-cases/use-load";

export interface ChannelListItemViewModel {
	readonly id: string;
	/** The route param (`/channels/$channel`). */
	readonly name: string;
	readonly label: string;
	readonly topic: string;
}

/** Every channel in the org: loaded once, then live from `channel.created` events. */
export function useChannelList() {
	const service = useInjected(ChannelsServiceToken);
	const channels = useChannelsRepository();
	useLoad(useCallback(() => service.loadChannels(), [service]));
	const items: readonly ChannelListItemViewModel[] = channels.map((channel) => ({
		id: channel.id,
		name: channel.name,
		label: translate("channels.name", { name: channel.name }),
		topic: channel.topic,
	}));
	return { viewModel: { items, isEmpty: items.length === 0 }, handlers: {} };
}
