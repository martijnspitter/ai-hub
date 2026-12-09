import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import type { CardContext } from "@/features/cards";
import type { ThreadSummary } from "@/features/channels";
import { toStateLabel } from "@/features/channels";
import type { MessageViewModel } from "../types/message.types";
import { toMessageViewModel } from "./message.mapper";

/** A top-level message of a chat: it starts a thread, with how many replies it has and when the last came. */
export interface TimelineItemViewModel {
	readonly id: string;
	readonly path: string;
	readonly message: MessageViewModel;
	readonly replies: string;
	readonly lastReply: string;
	/** "Closed" or "Archived" (#287); null while the thread is open. */
	readonly stateLabel: string | null;
}

export function toTimelineItemViewModel(
	summary: ThreadSummary,
	context: CardContext,
	path: string,
): TimelineItemViewModel {
	return {
		id: summary.id,
		path,
		stateLabel: toStateLabel(summary),
		message: toMessageViewModel(summary.root, context, path),
		replies:
			summary.replyCount === 0
				? translate("chat.reply")
				: summary.replyCount === 1
					? translate("threads.replies.one")
					: translate("threads.replies.other", { count: summary.replyCount }),
		lastReply:
			summary.replyCount === 0
				? ""
				: translate("threads.lastActivity", { time: formatDateTime(summary.lastActivityAt) }),
	};
}
