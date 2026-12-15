import type { ListRow } from "@/core/actions/use-list-selection";
import { formatDateTime } from "@/core/i18n/format";
import { type TranslationKey, translate } from "@/core/i18n/translate";
import { toAskContextViewModel } from "@/features/asks";
import { paths } from "@/shared/lib/paths";
import {
	type AskConfirmation,
	type AskNoteDraft,
	askNoteMaxLength,
	type InboxAsk,
	type InboxItemKind,
	type InboxRecord,
} from "../types/inbox.types";
import type { InboxAskViewModel, InboxItemViewModel } from "../types/inbox-item.types";

const kinds: Record<InboxItemKind, TranslationKey> = {
	mention: "inbox.kind.mention",
	dm: "inbox.kind.dm",
	reply: "inbox.kind.reply",
	ask: "inbox.kind.ask",
	follow: "inbox.kind.follow",
	confused: "inbox.kind.confused",
	scheduled_message_failed: "inbox.kind.scheduledFailed",
};

/** Why a scheduled message wasn't posted, in plain words, by the code of the write it would have been (#309). */
const failureReasons: Readonly<Record<string, TranslationKey>> = {
	thread_not_found: "inbox.scheduled.reason.thread_not_found",
	conversation_not_found: "inbox.scheduled.reason.conversation_not_found",
	channel_not_found: "inbox.scheduled.reason.channel_not_found",
	scheduled_author_inactive: "inbox.scheduled.reason.scheduled_author_inactive",
	agent_loop_limit: "inbox.scheduled.reason.agent_loop_limit",
	agent_budget_exceeded: "inbox.scheduled.reason.agent_budget_exceeded",
	secret_detected: "inbox.scheduled.reason.secret_detected",
	schedule_overdue: "inbox.scheduled.reason.schedule_overdue",
};

/** How much of the scheduled text the row shows. */
const snippetLength = 200;

/** How the fixed answers of approve and wake asks read; a choice's options are shown as they are. */
const answerLabels: Record<string, TranslationKey> = {
	approve: "inbox.ask.approve",
	approve_talk: "inbox.ask.approveTalk",
	approve_thread: "inbox.ask.approveThread",
	deny: "inbox.ask.deny",
};

/** An item as the inbox shows it; `confirming`: the answer waiting for confirmation in the inbox, if any. */
export function toInboxItemViewModel(
	{ item, channelName }: InboxRecord,
	confirming: AskConfirmation | null,
	pending: Readonly<Record<string, string>> = {},
	notes: Readonly<Record<string, AskNoteDraft>> = {},
	/** The asks whose context is open (#621), and whether a narrow screen shows it as a sheet. */
	contexts: { readonly expanded: Readonly<Record<string, true>>; readonly narrow: boolean } = {
		expanded: {},
		narrow: false,
	},
): InboxItemViewModel {
	if (item.kind === "scheduled_message_failed") {
		return toScheduledFailedViewModel({ item, channelName });
	}
	return {
		id: item.id,
		why:
			item.kind === "confused"
				? translate("inbox.confused", { who: confusedBy(item.message) })
				: translate(item.ask?.kind === "wake" ? "inbox.kind.wake" : kinds[item.kind]),
		author: item.message?.author.display_name ?? "",
		where:
			channelName === null
				? translate("inbox.where.direct")
				: translate("channels.name", { name: channelName }),
		time: formatDateTime(item.createdAt),
		body: item.message?.body ?? "",
		reason: null,
		icon: null,
		openLabel: translate("inbox.open"),
		target:
			channelName === null
				? { kind: "direct", conversationId: item.spaceId, threadId: item.threadId }
				: { kind: "channel", channel: channelName, threadId: item.threadId },
		path:
			channelName === null
				? paths.conversationThread(item.spaceId, item.threadId)
				: paths.channelThread(channelName, item.threadId),
		ask:
			item.ask && item.ask.state === "open"
				? toAskViewModel(
						item.ask,
						confirming?.itemId === item.id ? confirming.answer : null,
						pending[item.ask.id] ?? null,
						notes[item.ask.id] ?? null,
						contexts,
					)
				: null,
	};
}

/**
 * An item that says a scheduled message was not posted (#309): why, where it was going and the start of what it said. It
 * is about no message, so it has no author, and "open" goes to the Scheduled list, where the text can be copied or cancelled.
 */
function toScheduledFailedViewModel({ item, channelName }: InboxRecord): InboxItemViewModel {
	const scheduled = item.scheduled;
	const place =
		channelName === null
			? translate("inbox.where.direct")
			: translate("channels.name", { name: channelName });
	const text = (scheduled?.body ?? "").trim();
	return {
		id: item.id,
		why: translate(kinds[item.kind]),
		author: "",
		where: translate(
			scheduled?.kind === "reply" ? "inbox.scheduled.whereReply" : "inbox.scheduled.whereNew",
			{ place },
		),
		time: formatDateTime(item.createdAt),
		body: text.length > snippetLength ? `${text.slice(0, snippetLength - 1)}…` : text,
		reason: reasonOf(scheduled),
		icon: "blocked",
		openLabel: translate("inbox.scheduled.open"),
		target:
			channelName === null
				? { kind: "direct", conversationId: item.spaceId, threadId: item.threadId }
				: { kind: "channel", channel: channelName, threadId: item.threadId },
		path: paths.scheduled,
		ask: null,
	};
}

function reasonOf(scheduled: InboxRecord["item"]["scheduled"]): string {
	const key = failureReasons[scheduled?.failureCode ?? ""];
	if (key) {
		return translate(key);
	}
	return scheduled?.failureMessage
		? translate("inbox.scheduled.reason.other", { message: scheduled.failureMessage })
		: translate("inbox.scheduled.reason.unknown");
}

/** Who reacted ❓ to your agent's message (#359): "Bob", "Bob and Anna", or "Someone" when the message doesn't say. */
function confusedBy(message: InboxRecord["item"]["message"]): string {
	const names =
		message?.reactions
			?.find((reaction) => reaction.emoji === "❓")
			?.actors.map((actor) => actor.display_name) ?? [];
	return names.length === 0 ? translate("inbox.confused.someone") : names.join(", ");
}

function toAskViewModel(
	ask: InboxAsk,
	confirming: string | null,
	pending: string | null,
	note: AskNoteDraft | null,
	contexts: { readonly expanded: Readonly<Record<string, true>>; readonly narrow: boolean },
): InboxAskViewModel {
	const fixed = ask.kind === "approve" || ask.kind === "wake";
	const label = (answer: string) => {
		const key = answerLabels[answer];
		return fixed && key ? translate(key) : answer;
	};
	return {
		id: ask.id,
		// An answer on its way (#292) leaves no buttons: Undo is in the toast.
		answers: (pending === null ? ask.options : []).map((answer) => ({
			answer,
			label: label(answer),
			variant: answer === "deny" ? "secondary" : "primary",
			confirm: ask.irreversible && answer !== "deny",
		})),
		pending: pending === null ? null : translate("inbox.ask.pending", { answer: label(pending) }),
		textHint:
			ask.kind === "text" && pending === null
				? translate("inbox.ask.textHint", { id: ask.id })
				: null,
		confirming:
			confirming === null
				? null
				: translate("card.approval.confirm", { answer: label(confirming) }),
		// Only a choice or approve ask takes a note: the hub refuses it on the others (`note_not_allowed`).
		note:
			(ask.kind === "choice" || ask.kind === "approve") && pending === null
				? { open: note?.open ?? false, text: note?.text ?? "", maxLength: askNoteMaxLength }
				: null,
		context: toAskContextViewModel(
			ask.id,
			ask.detail,
			{ expanded: contexts.expanded[ask.id] === true && pending === null, narrow: contexts.narrow },
			label,
		),
	};
}

/**
 * What the actions on the focused item need (see `actions/inbox.action.ts`): its id and where "open" goes.
 */
export function toItemSelection(item: InboxItemViewModel): Record<string, string> {
	return { itemId: item.id, path: item.path };
}

/**
 * What the ask actions need while an inbox item with an open ask has focus (see `actions/ask.action.ts`): which item
 * and ask, the view scope a confirmation waits in, and whether approving or denying is an option and needs confirming.
 */
export function toAskSelection(item: InboxItemViewModel, scope: string): Record<string, string> {
	const ask = item.ask;
	if (!ask) {
		return {};
	}
	const approve = ask.answers.find((answer) => answer.answer === "approve");
	const deny = ask.answers.find((answer) => answer.answer === "deny");
	return {
		itemId: item.id,
		askId: ask.id,
		scope,
		...(ask.note && ask.confirming === null ? { canNote: "true" } : {}),
		// What `a` and `d` send with the answer (#734): the note typed so far, as the buttons do.
		...(ask.note?.text.trim() ? { note: ask.note.text } : {}),
		...(ask.context ? { hasContext: "true", expanded: String(ask.context.expanded) } : {}),
		...(approve ? { approve: approve.confirm ? "confirm" : "answer" } : {}),
		...(deny ? { deny: "answer" } : {}),
	};
}

/** The inbox as one selectable list: each item's id, where `enter` goes and what its own actions need. */
export function toInboxRows(items: readonly InboxItemViewModel[], scope: string): ListRow[] {
	return items.map((item) => ({
		id: item.id,
		openPath: item.path,
		itemContexts: item.ask ? ["inbox-item", "ask"] : ["inbox-item"],
		itemData: { ...toItemSelection(item), ...toAskSelection(item, scope) },
	}));
}

/**
 * An answer in words for the toast that offers Undo (#292): the fixed answers read as on the buttons, and whether a
 * note goes with it (#734), so a note that was lost or wrong can still be undone.
 */
export function toPendingAnswerViewModel(answer: string, withNote: boolean): string {
	const key = answerLabels[answer];
	return translate(withNote ? "pendingAnswer.titleWithNote" : "pendingAnswer.title", {
		answer: key ? translate(key) : answer,
	});
}
