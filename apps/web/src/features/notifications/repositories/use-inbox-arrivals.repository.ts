import { useSelector } from "react-redux";
import {
	type ChannelsRootState,
	type MessagesRootState,
	selectChannelById,
	selectMessage,
} from "@/features/channels";
import { type NotificationsRootState, selectInboxArrivals } from "../store/notifications.slice";
import type { InboxArrivalRecord } from "../types/notifications.types";

type State = NotificationsRootState & MessagesRootState & ChannelsRootState;

/** New inbox items waiting to be shown, each with its message (null until it arrives) and channel. */
export function useInboxArrivalsRepository(): readonly InboxArrivalRecord[] {
	const arrivals = useSelector(selectInboxArrivals);
	return useSelector(
		(state: State) =>
			arrivals.map((arrival) => ({
				arrival,
				message: selectMessage(state, arrival.messageId),
				channelName: selectChannelById(state, arrival.spaceId)?.name ?? null,
			})),
		sameRecords,
	);
}

function sameRecords(a: readonly InboxArrivalRecord[], b: readonly InboxArrivalRecord[]): boolean {
	return (
		a.length === b.length &&
		a.every(
			(record, i) =>
				record.arrival === b[i]?.arrival &&
				record.message === b[i]?.message &&
				record.channelName === b[i]?.channelName,
		)
	);
}
