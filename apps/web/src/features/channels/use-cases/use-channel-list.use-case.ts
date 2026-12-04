import { useEffect, useId } from "react";
import { useListSelection } from "@/core/actions/use-list-selection";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";
import { useChannelsRepository } from "../repositories/use-channels.repository";
import { ChannelsServiceToken } from "../services/channels.service";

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
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const channels = useChannelsRepository();
	useEffect(() => {
		void service.loadChannels();
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);
	const items: readonly ChannelListItemViewModel[] = channels.map((channel) => ({
		id: channel.id,
		name: channel.name,
		label: translate("channels.name", { name: channel.name }),
		topic: channel.topic,
	}));
	// `j`/`k`/`enter` through the channels; enter opens the selected one.
	const list = useListSelection(
		scope,
		items.map((item) => ({ id: item.id, openPath: paths.channel(item.name) })),
	);
	return {
		viewModel: { items, isEmpty: items.length === 0, selectedId: list.selectedId },
		handlers: { ...list.handlers },
	};
}
