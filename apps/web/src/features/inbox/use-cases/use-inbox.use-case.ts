import { useCallback, useEffect, useState } from "react";
import { useInjected } from "@/core/di/use-injected";
import { formatDateTime } from "@/core/i18n/format";
import { type TranslationKey, translate } from "@/core/i18n/translate";
import { type InboxRecord, useInboxRepository } from "../repositories/use-inbox.repository";
import { InboxServiceToken } from "../services/inbox.service";
import type { InboxAsk, InboxItemKind } from "../types/inbox.types";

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
	/** Items of kind ask: how to answer it here. */
	readonly ask: InboxAskViewModel | null;
}

export interface InboxAskViewModel {
	readonly id: string;
	/** One button per answer it takes. */
	readonly answers: readonly {
		readonly answer: string;
		readonly label: string;
		readonly variant: "primary" | "secondary";
		/** It can't be undone: pressing it asks for a confirmation first (#90). */
		readonly confirm: boolean;
	}[];
	/** Text asks are answered in words: where to do that. */
	readonly textHint: string | null;
	/** The answer waiting for your confirmation, as a question; null when none is. */
	readonly confirming: string | null;
}

/** An answer that can't be undone, waiting for confirmation. */
interface Confirming {
	readonly itemId: string;
	readonly askId: string;
	readonly answer: string;
}

const kinds: Record<InboxItemKind, TranslationKey> = {
	mention: "inbox.kind.mention",
	dm: "inbox.kind.dm",
	reply: "inbox.kind.reply",
	ask: "inbox.kind.ask",
};

/** How the fixed answers of approve and wake asks read; a choice's options are shown as they are. */
const answerLabels: Record<string, TranslationKey> = {
	approve: "inbox.ask.approve",
	approve_talk: "inbox.ask.approveTalk",
	deny: "inbox.ask.deny",
};

/**
 * Your inbox: what needs you, newest first. Open jumps to the thread; Done marks the item done; an ask is answered
 * with one of its answers (the hub decides who may answer).
 */
export function useInbox() {
	const service = useInjected(InboxServiceToken);
	const { items, loaded } = useInboxRepository();
	const load = useCallback(() => service.load(), [service]);
	const [confirming, setConfirming] = useState<Confirming | null>(null);
	useEffect(() => {
		void load();
	}, [load]);
	return {
		viewModel: {
			items: items.map((record) => toItem(record, confirming)),
			loaded,
			isEmpty: loaded && items.length === 0,
		},
		handlers: {
			onDone: (itemId: string) => service.complete([itemId]),
			onAnswer: (itemId: string, askId: string, answer: string, confirm: boolean) => {
				if (confirm) {
					setConfirming({ itemId, askId, answer });
					return;
				}
				setConfirming(null);
				void service.answer(itemId, askId, answer);
			},
			onConfirmAnswer: () => {
				if (confirming) {
					setConfirming(null);
					void service.answer(confirming.itemId, confirming.askId, confirming.answer);
				}
			},
			onCancelAnswer: () => setConfirming(null),
		},
	};
}

function toItem(
	{ item, channelName }: InboxRecord,
	confirming: Confirming | null,
): InboxItemViewModel {
	return {
		id: item.id,
		why: translate(item.ask?.kind === "wake" ? "inbox.kind.wake" : kinds[item.kind]),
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
		ask:
			item.ask && item.ask.state === "open"
				? toAsk(item.ask, confirming?.itemId === item.id ? confirming.answer : null)
				: null,
	};
}

function toAsk(ask: InboxAsk, confirming: string | null): InboxAskViewModel {
	const fixed = ask.kind === "approve" || ask.kind === "wake";
	const label = (answer: string) => {
		const key = answerLabels[answer];
		return fixed && key ? translate(key) : answer;
	};
	return {
		id: ask.id,
		answers: ask.options.map((answer) => ({
			answer,
			label: label(answer),
			variant: answer === "deny" ? "secondary" : "primary",
			confirm: ask.irreversible && answer !== "deny",
		})),
		textHint: ask.kind === "text" ? translate("inbox.ask.textHint", { id: ask.id }) : null,
		confirming:
			confirming === null
				? null
				: translate("card.approval.confirm", { answer: label(confirming) }),
	};
}
