import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import type { ThreadSummary } from "@/features/channels";
import type { CardContext } from "../types/card.types";
import type { MessageViewModel } from "../types/message.types";
import { toMessageViewModel } from "./message.mapper";

/** A top-level message of a chat: it starts a thread, with how many replies it has and when the last came. */
export interface TimelineItemViewModel {
	readonly id: string;
	readonly message: MessageViewModel;
	readonly replies: string;
	readonly lastReply: string;
	readonly isOpen: boolean;
}

/** openId: the thread open beside the chat, if any. */
export function toTimelineItemViewModel(
	summary: ThreadSummary,
	openId: string | null,
	context: CardContext,
): TimelineItemViewModel {
	return {
		id: summary.id,
		message: toMessageViewModel(summary.root, context),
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
		isOpen: summary.id === openId,
	};
}
