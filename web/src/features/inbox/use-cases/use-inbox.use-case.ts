import { useCallback, useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { formatDateTime } from "@/core/i18n/format";
import { type TranslationKey, translate } from "@/core/i18n/translate";
import { type InboxRecord, useInboxRepository } from "../repositories/use-inbox.repository";
import { InboxServiceToken } from "../services/inbox.service";
import type { InboxItemKind } from "../types/inbox.types";

/** Where an item's thread opens: in its channel, or in its direct conversation. */
export type InboxItemTarget =
	| { readonly kind: "channel"; readonly channel: string; readonly threadId: string }
	| { readonly kind: "direct"; readonly conversationId: string; readonly threadId: string };

export interface InboxItemViewModel {
	readonly id: string;
	readonly why: string;
	readonly author: string;
	readonly where: string;
	readonly time: string;
	/** Markdown; empty while the message is unknown. */
	readonly body: string;
	readonly target: InboxItemTarget;
}

const kinds: Record<InboxItemKind, TranslationKey> = {
	mention: "inbox.kind.mention",
	dm: "inbox.kind.dm",
	reply: "inbox.kind.reply",
};

/** Your inbox: what needs you, newest first. Open jumps to the thread; Done marks the item done. */
export function useInbox() {
	const service = useInjected(InboxServiceToken);
	const { items, loaded } = useInboxRepository();
	const load = useCallback(() => service.load(), [service]);
	useEffect(() => {
		void load();
	}, [load]);
	return {
		viewModel: { items: items.map(toItem), loaded, isEmpty: loaded && items.length === 0 },
		handlers: { onDone: (itemId: string) => service.complete([itemId]) },
	};
}

function toItem({ item, channelName }: InboxRecord): InboxItemViewModel {
	return {
		id: item.id,
		why: translate(kinds[item.kind]),
		author: item.message?.author.display_name ?? "",
		where:
			channelName === null
				? translate("inbox.where.direct")
				: translate("channels.name", { name: channelName }),
		time: formatDateTime(item.createdAt),
		body: item.message?.body ?? "",
		target:
			channelName === null
				? { kind: "direct", conversationId: item.spaceId, threadId: item.threadId }
				: { kind: "channel", channel: channelName, threadId: item.threadId },
	};
}
