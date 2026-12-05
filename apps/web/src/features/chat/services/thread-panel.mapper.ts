import { translate } from "@/core/i18n/translate";
import { extractReferences, type ReferenceKind, referenceFromUrl } from "@/shared/lib/references";
import type { MessageViewModel } from "../types/message.types";
import type { ThreadPanelViewModel } from "../types/thread.types";

/**
 * What the side panel of an open thread shows, from its messages: the participants (once each, by handle), the pull
 * requests and issues its `link@1` cards point at (once each, by url) and the session log (every `status@1` card).
 * Items a message body mentions (a URL, `acme/web-app#12`, and `#12` when the thread's `repo` is known; never in code)
 * are listed too, once each, after the cards. A deleted message contributes nothing.
 */
export function toThreadPanelViewModel(
	messages: readonly MessageViewModel[],
	repo?: string | null,
): ThreadPanelViewModel {
	const participants = new Map<string, ThreadPanelViewModel["participants"][number]>();
	const linked = new Map<string, ThreadPanelViewModel["linked"][number]>();
	const log: Array<ThreadPanelViewModel["log"][number]> = [];
	for (const message of messages) {
		if (message.deleted) {
			continue;
		}
		if (!participants.has(message.author.handle)) {
			participants.set(message.author.handle, {
				key: message.author.handle,
				author: message.author,
			});
		}
		for (const card of message.cards) {
			if (card.kind === "link@1") {
				// The newest card for a url wins: its state is the latest known.
				linked.set(card.url, {
					key: card.url,
					title: card.title,
					where: card.where,
					kind: card.linkKind,
					url: card.url,
					state: card.state,
				});
			} else if (card.kind === "status@1") {
				log.push({
					key: `${message.id}/${card.key}`,
					title: card.title,
					state: card.state,
					tone: card.tone,
					time: message.time,
				});
			}
		}
	}
	// The mentioned items come after every card, so a card (with its title and state) wins over a mention of its item.
	const known = new Set(
		[...linked.values()].map((item) => referenceFromUrl(item.url)?.key ?? item.url),
	);
	for (const message of messages) {
		if (message.deleted) {
			continue;
		}
		for (const reference of extractReferences(message.body, { repo })) {
			if (!known.has(reference.key)) {
				known.add(reference.key);
				linked.set(reference.url, {
					key: reference.url,
					title: reference.comment ? `${reference.label} (${commentWord()})` : reference.label,
					where: "",
					kind: kindLabel(reference.kind),
					url: reference.url,
					state: null,
				});
			}
		}
	}
	return { participants: [...participants.values()], linked: [...linked.values()], log };
}

const commentWord = () => translate("markdown.reference.comment");

function kindLabel(kind: ReferenceKind): string {
	return translate(`panel.linked.kind.${kind}`);
}
