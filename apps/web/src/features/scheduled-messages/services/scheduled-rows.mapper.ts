import type { ListRow } from "@/core/actions/use-list-selection";
import { translate } from "@/core/i18n/translate";
import type { ScheduledMessage, ScheduledRowViewModel } from "../types/scheduled-message.types";
import { relativeOf, toDateInput, toTimeInput, whenOf } from "./schedule-time.mapper";

const SNIPPET_MAX = 140;

/** The first line with something on it, cut at 140 characters. */
export function snippetOf(body: string): string {
	const line =
		body
			.split("\n")
			.find((text) => text.trim() !== "")
			?.trim() ?? "";
	return line.length > SNIPPET_MAX ? `${line.slice(0, SNIPPET_MAX - 1).trimEnd()}…` : line;
}

/** Soonest first: the order they go out in. */
export function inSendOrder(messages: readonly ScheduledMessage[]): readonly ScheduledMessage[] {
	return [...messages].sort(
		(a, b) => Date.parse(a.sendAt) - Date.parse(b.sendAt) || a.id.localeCompare(b.id),
	);
}

/** One scheduled message as the list draws it. */
export function toScheduledRowViewModel(
	message: ScheduledMessage,
	now: number,
): ScheduledRowViewModel {
	const at = Date.parse(message.sendAt);
	const sending = message.state === "sending" || at <= now;
	return {
		id: message.id,
		where: message.target.where,
		thread:
			message.target.threadId === null
				? translate("scheduled.row.newThread")
				: message.target.threadTitle || translate("scheduled.row.thread"),
		snippet: snippetOf(message.body),
		when: whenOf(at, now),
		datetime: message.sendAt,
		relative: sending ? translate("scheduled.relative.sending") : relativeOf(at, now),
		sending,
	};
}

/** The list as one selectable list: the selected row's own actions (`scheduled-message`) need its id, text, time and `where`. */
export function toScheduledListRows(
	messages: readonly ScheduledMessage[],
	scope: string,
): ListRow[] {
	return messages.map((message) => {
		const at = Date.parse(message.sendAt);
		return {
			id: message.id,
			itemContexts: ["scheduled-message"],
			itemData: {
				scope,
				scheduledId: message.id,
				body: message.body,
				where: message.target.where,
				date: toDateInput(at),
				time: toTimeInput(at),
				sending: String(message.state === "sending"),
			},
		};
	});
}

/** The messages scheduled for one place: a thread, or the space's new threads when `threadId` is null. */
export function scheduledHere(
	messages: readonly ScheduledMessage[],
	spaceId: string,
	threadId: string | null,
): readonly ScheduledMessage[] {
	return inSendOrder(
		messages.filter(
			(message) => message.target.spaceId === spaceId && message.target.threadId === threadId,
		),
	);
}

/** `Scheduled (2)`: the count as the list's heading and the composer's line say it. */
export function scheduledCountLabel(count: number): string {
	return translate("scheduled.count", { count });
}
