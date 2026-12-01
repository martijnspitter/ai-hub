import { useCallback } from "react";
import { useInjected } from "@/core/di/use-injected";
import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { useChannelRepository } from "../repositories/use-channel.repository";
import { useChannelThreadsRepository } from "../repositories/use-channel-threads.repository";
import { ChannelsServiceToken } from "../services/channels.service";
import type { ThreadSummary } from "../types/channel.types";
import { type MessageViewModel, toMessageViewModel } from "./message.view-model";
import { useLoad } from "./use-load";

export interface ThreadListItemViewModel {
	readonly id: string;
	readonly root: MessageViewModel;
	readonly replies: string;
	readonly lastActivity: string;
}

/** A channel's threads, latest activity first: loaded on open, then live from `message.posted` events. */
export function useChannel(channelName: string) {
	const service = useInjected(ChannelsServiceToken);
	const channel = useChannelRepository(channelName);
	const threads = useChannelThreadsRepository(channel?.id ?? null);
	const { status, retry } = useLoad(
		useCallback(() => service.loadThreads(channelName), [service, channelName]),
	);
	const items = threads.map(toThreadListItem);
	return {
		viewModel: {
			name: channelName,
			title: translate("channels.name", { name: channelName }),
			topic: channel?.topic ?? "",
			status,
			items,
			isEmpty: items.length === 0,
		},
		handlers: { onRetry: retry },
	};
}

function toThreadListItem(thread: ThreadSummary): ThreadListItemViewModel {
	return {
		id: thread.id,
		root: toMessageViewModel(thread.root),
		replies:
			thread.replyCount === 0
				? translate("threads.replies.none")
				: thread.replyCount === 1
					? translate("threads.replies.one")
					: translate("threads.replies.other", { count: thread.replyCount }),
		lastActivity: translate("threads.lastActivity", {
			time: formatDateTime(thread.lastActivityAt),
		}),
	};
}
