import type { ListRow } from "@/core/actions/use-list-selection";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import {
	relativeOf,
	type ScheduledFailure,
	type ScheduledMessage,
	toDateInput,
	toTimeInput,
	whenOf,
} from "@/features/scheduled-messages";
import type { ScheduledRowViewModel } from "../types/scheduled-list.types";
import type { ScheduledPlace } from "./scheduled-places.mapper";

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

/**
 * Why a scheduled message was not posted, in plain words: ours for the codes the hub gives (`scheduled.failure.<code>`,
 * naming where it was going), the hub's own words for one we don't know.
 */
export function failureWords(failure: ScheduledFailure, where: string): string {
	const key = `scheduled.failure.${failure.code}`;
	return isTranslationKey(key) ? translate(key, { where }) : failure.message;
}

/** One scheduled message as the list draws it: `place` names where it goes. */
export function toScheduledRowViewModel(
	message: ScheduledMessage,
	place: ScheduledPlace,
	now: number,
): ScheduledRowViewModel {
	const at = Date.parse(message.sendAt);
	const failed = message.state === "failed";
	const sending = !failed && at <= now;
	return {
		id: message.id,
		where: place.where,
		thread:
			message.threadId === null
				? translate("scheduled.row.newThread")
				: place.threadTitle || translate("scheduled.row.thread"),
		snippet: snippetOf(message.body),
		when: whenOf(at, now),
		datetime: message.sendAt,
		relative: failed ? "" : sending ? translate("scheduled.relative.sending") : relativeOf(at, now),
		state: failed ? "failed" : sending ? "sending" : "pending",
		failure: message.failure ? failureWords(message.failure, place.where) : "",
	};
}

/** The list as one selectable list: the selected row's own actions (`scheduled-message`) need its id, version, text, time and `where`. */
export function toScheduledListRows(
	messages: readonly ScheduledMessage[],
	places: Readonly<Record<string, ScheduledPlace>>,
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
				version: String(message.version),
				state: message.state,
				body: message.body,
				snippet: snippetOf(message.body),
				where: places[message.id]?.where ?? "",
				date: toDateInput(at),
				time: toTimeInput(at),
			},
		};
	});
}
