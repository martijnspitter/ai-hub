import { useSelector } from "react-redux";
import {
	type ChannelsRootState,
	type MessagesRootState,
	selectChannelById,
	selectMessage,
} from "@/features/channels";
import { type InboxRootState, selectInboxItems, selectInboxLoaded } from "../store/inbox.slice";
import type { InboxItem } from "../types/inbox.types";

export interface InboxRecord {
	readonly item: InboxItem;
	/** The channel's name when the item is in a channel; null for a direct conversation. */
	readonly channelName: string | null;
}

type State = InboxRootState & MessagesRootState & ChannelsRootState;

/** Your open inbox items, newest first, each with its message (embedded, or from the messages projection). */
export function useInboxRepository(): {
	readonly items: readonly InboxRecord[];
	readonly loaded: boolean;
} {
	const items = useSelector(selectInboxItems);
	const loaded = useSelector(selectInboxLoaded);
	const records = useSelector(
		(state: State) =>
			items.map((item) => ({
				item: item.message ? item : { ...item, message: selectMessage(state, item.messageId) },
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
				record.channelName === b[i]?.channelName,
		)
	);
}
