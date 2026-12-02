import { useSelector } from "react-redux";
import {
	type ChannelsRootState,
	type MessagesRootState,
	selectChannelById,
	selectMessage,
} from "@/features/channels";
import {
	type InboxRootState,
	selectInboxAsk,
	selectInboxItems,
	selectInboxLoaded,
} from "../store/inbox.slice";
import type { InboxItem } from "../types/inbox.types";

export interface InboxRecord {
	readonly item: InboxItem;
	/** The channel's name when the item is in a channel; null for a direct conversation. */
	readonly channelName: string | null;
}

type State = InboxRootState & MessagesRootState & ChannelsRootState;

/**
 * Your open inbox items, newest first, each with its message (embedded, or from the messages projection) and, for
 * asks, the ask as it is now (from the asks projection, or embedded).
 */
export function useInboxRepository(): {
	readonly items: readonly InboxRecord[];
	readonly loaded: boolean;
} {
	const items = useSelector(selectInboxItems);
	const loaded = useSelector(selectInboxLoaded);
	const records = useSelector(
		(state: State) =>
			items.map((item) => ({
				item: {
					...item,
					message: item.message ?? selectMessage(state, item.messageId),
					ask: item.kind === "ask" ? (selectInboxAsk(state, item.messageId) ?? item.ask) : null,
				},
				channelName: selectChannelById(state, item.spaceId)?.name ?? null,
			})),
		shallowRecords,
	);
	return { items: records, loaded };
}

function shallowRecords(a: readonly InboxRecord[], b: readonly InboxRecord[]): boolean {
	return (
		a.length === b.length &&
		a.every(
			(record, i) =>
				record.item.id === b[i]?.item.id &&
				record.item.message === b[i]?.item.message &&
				record.item.ask === b[i]?.item.ask &&
				record.channelName === b[i]?.channelName,
		)
	);
}
