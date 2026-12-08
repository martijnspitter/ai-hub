import { translate } from "@/core/i18n/translate";
import type { Message, ThreadSummary } from "../types/channel.types";

/** "Closed" or "Archived" for a thread that is, null for one that is open (#287). */
export function toStateLabel(summary: Pick<ThreadSummary, "state">): string | null {
	return summary.state === "closed"
		? translate("thread.state.closed")
		: summary.state === "archived"
			? translate("thread.state.archived")
			: null;
}

/** The title of the thread this message starts; empty while the message isn't loaded yet. */
export function toThreadTitle(root: Message | undefined): string {
	if (!root) {
		return "";
	}
	return root.deleted ? translate("threads.list.deleted") : threadTitle(root.body);
}

/**
 * A thread's title: the first line of its first message with text in it, without the Markdown marks around it
 * (headings, quotes, list bullets, emphasis, code ticks). Code counts only when the message is nothing but code.
 */
export function threadTitle(body: string): string {
	let inFence = false;
	let firstCode = "";
	for (const raw of body.split("\n")) {
		const line = raw.trim();
		if (line.startsWith("```") || line.startsWith("~~~")) {
			inFence = !inFence;
			continue;
		}
		if (inFence) {
			firstCode ||= line;
			continue;
		}
		const text = line
			.replace(/^(?:#{1,6}\s+|>\s*|[-*+]\s+|\d+[.)]\s+)+/, "")
			.replace(/[*_`~]/g, "")
			.trim();
		if (text !== "") {
			return text;
		}
	}
	return firstCode || translate("threads.list.untitled");
}
