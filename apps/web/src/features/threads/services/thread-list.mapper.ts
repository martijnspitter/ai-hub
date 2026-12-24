import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { type ThreadSummary, toStateLabel, toThreadTitle } from "@/features/channels";
import { toAuthorViewModel } from "@/features/messages";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type { ThreadListItemViewModel } from "../types/thread.types";

/**
 * A space's threads as the compact list beside an open thread (#159), latest activity first. unread: open inbox items
 * per thread id; meId: who is looking, so their own threads read "You" (#160).
 */
export function toThreadListItemViewModels(
	threads: readonly ThreadSummary[],
	openId: string | null,
	unread: Readonly<Record<string, number>>,
	meId: string | null,
): ThreadListItemViewModel[] {
	return [...threads]
		.sort(
			(a, b) => compareTimestamps(b.lastActivityAt, a.lastActivityAt) || a.id.localeCompare(b.id),
		)
		.map((summary) => {
			const unreadCount = unread[summary.id] ?? 0;
			return {
				id: summary.id,
				title: toThreadTitle(summary.root),
				byline: translate("threads.list.byline", {
					author: toAuthorViewModel(summary.root.author, meId).name,
					replies:
						summary.replyCount === 0
							? translate("threads.replies.none")
							: summary.replyCount === 1
								? translate("threads.replies.one")
								: translate("threads.replies.other", { count: summary.replyCount }),
				}),
				unread: unreadCount > 0 ? translate("chat.unread", { count: unreadCount }) : null,
				unreadCount,
				isOpen: summary.id === openId,
				stateLabel: toStateLabel(summary),
			};
		});
}

/** When and why a thread was closed, for the tooltip of its mark; empty while it is open. */
export function toStateHint(
	summary: Pick<ThreadSummary, "state" | "closeReason" | "closedAt" | "archivedAt">,
): string {
	const at = summary.state === "archived" ? summary.archivedAt : summary.closedAt;
	if (summary.state === "open" || !at) {
		return "";
	}
	const when = formatDateTime(at);
	const key =
		summary.state === "archived"
			? "thread.state.archivedHint"
			: summary.closeReason === "inactive"
				? "thread.state.closedInactiveHint"
				: "thread.state.closedHint";
	return translate(key, { time: when });
}
