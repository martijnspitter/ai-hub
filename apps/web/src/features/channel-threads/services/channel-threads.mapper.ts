import { translate } from "@/core/i18n/translate";
import { type ThreadSummary, toStateLabel, toThreadTitle } from "@/features/channels";
import type { ChannelThreadRowViewModel } from "../types/channel-threads.types";

/** What the mapper needs to know about the person looking, per thread id. */
export interface ThreadMarks {
	/** Open inbox items per thread. */
	readonly unread: Readonly<Record<string, number>>;
	/** Threads with an open mention or ask for you. */
	readonly needsYou: Readonly<Record<string, true>>;
	/** Threads where an agent is at work. */
	readonly working: Readonly<Record<string, true>>;
	/** The channel's own setting for you: a thread's own (not `normal`) wins over it (#295). */
	readonly channelNotify: string;
}

/**
 * One row under a channel (#553): the thread's first line, its unread marker (a count; for a muted thread, or one in a
 * muted channel, no count and a dot while a mention or ask is waiting, #295), the working mark (#332) and "Closed".
 */
export function toChannelThreadRow(
	thread: ThreadSummary,
	marks: ThreadMarks,
): ChannelThreadRowViewModel {
	const own = thread.notify ?? "normal";
	const muted = (own === "normal" ? marks.channelNotify : own) === "muted";
	const count = marks.unread[thread.id] ?? 0;
	const unread = muted ? 0 : count;
	return {
		id: thread.id,
		title: toThreadTitle(thread.root),
		unread,
		dot: muted && marks.needsYou[thread.id] === true,
		unreadLabel: unread > 0 ? translate("chat.unread", { count: unread }) : null,
		working: marks.working[thread.id] === true,
		closedLabel: toStateLabel(thread),
	};
}

/** The threads where something needs you: an open mention or ask. A muted thread shows a dot for these (#295). */
export function threadsNeedingYou(
	items: readonly { readonly kind: string; readonly threadId: string }[],
): Readonly<Record<string, true>> {
	const out: Record<string, true> = {};
	for (const item of items) {
		if (item.kind === "mention" || item.kind === "ask") {
			out[item.threadId] = true;
		}
	}
	return out;
}
