import { translate } from "@/core/i18n/translate";
import type { ScheduledMessage } from "../types/scheduled-message.types";

/** Soonest first: the order they go out in. */
export function inSendOrder(messages: readonly ScheduledMessage[]): readonly ScheduledMessage[] {
	return [...messages].sort(
		(a, b) => Date.parse(a.sendAt) - Date.parse(b.sendAt) || a.id.localeCompare(b.id),
	);
}

/**
 * The messages still waiting for one place: a thread, or the space's new threads when `threadId` is null. One that
 * failed is not waiting any more.
 */
export function scheduledHere(
	messages: readonly ScheduledMessage[],
	spaceId: string,
	threadId: string | null,
): readonly ScheduledMessage[] {
	return inSendOrder(
		messages.filter(
			(message) =>
				message.state === "pending" && message.spaceId === spaceId && message.threadId === threadId,
		),
	);
}

/** `Scheduled (2)`: the count as the list's heading and the composer's line say it. */
export function scheduledCountLabel(count: number): string {
	return translate("scheduled.count", { count });
}
