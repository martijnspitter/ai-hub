import { useCallback } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useThreadRepository } from "../repositories/use-thread.repository";
import { ChannelsServiceToken } from "../services/channels.service";
import { toMessageViewModel } from "./message.view-model";
import { useLoad } from "./use-load";

/** A thread, oldest message first: loaded on open, then live from `message.posted` events. */
export function useThread(channelName: string, threadId: string) {
	const service = useInjected(ChannelsServiceToken);
	const { messages } = useThreadRepository(threadId);
	const { status, retry } = useLoad(
		useCallback(() => service.loadThread(threadId), [service, threadId]),
	);
	return {
		viewModel: {
			channelName,
			channelLabel: translate("channels.name", { name: channelName }),
			title: translate("thread.title", { channel: channelName }),
			status,
			messages: messages.map(toMessageViewModel),
		},
		handlers: { onRetry: retry },
	};
}
