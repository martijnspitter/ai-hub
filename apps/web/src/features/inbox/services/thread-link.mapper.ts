import { paths } from "@/shared/lib/paths";
import type { InboxRecord } from "../types/inbox.types";

/**
 * Where `/threads/<id>` leads: the thread's own page, found through your open inbox item for it (a push, #427, names
 * only the thread). A thread with no open item (already read, or not yours) leads to the inbox.
 */
export function toThreadLinkPath(records: readonly InboxRecord[], threadId: string): string {
	const record = records.find(({ item }) => item.threadId === threadId);
	if (!record) {
		return paths.inbox;
	}
	return record.channelName === null
		? paths.conversationThread(record.item.spaceId, threadId)
		: paths.channelThread(record.channelName, threadId);
}
