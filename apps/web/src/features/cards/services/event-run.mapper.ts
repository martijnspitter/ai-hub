import { translate } from "@/core/i18n/translate";
import type { CardViewModel, EventLineViewModel, EventRunRow } from "../types/card.types";

/** A run of this many event lines or more is folded into one row (#636); shorter runs stay as they are. */
export const EVENT_FOLD_AT = 4;

type ExternalEvent = Extract<CardViewModel, { kind: "external_event@1" }>;

const eventsOf = (line: EventLineViewModel): ExternalEvent[] =>
	line.cards.filter((card): card is ExternalEvent => card.kind === "external_event@1");

/**
 * A thread's messages as rows: the messages that carry an `external_event@1` card (the hub's event lines, never a
 * person's message) that follow each other are one `events` row, folded when there are `EVENT_FOLD_AT` or more.
 */
export function toEventRuns<T extends EventLineViewModel>(
	messages: readonly T[],
): EventRunRow<T>[] {
	const rows: EventRunRow<T>[] = [];
	let run: T[] = [];
	const flush = () => {
		const first = run[0];
		if (first) {
			const sources = [...new Set(run.flatMap(eventsOf).map((card) => card.source))].join(", ");
			rows.push({
				kind: "events",
				key: first.id,
				folded: run.length >= EVENT_FOLD_AT,
				label: translate("card.external.fold", { count: run.length, sources }),
				lines: run,
			});
		}
		run = [];
	};
	for (const message of messages) {
		if (eventsOf(message).length > 0) {
			run.push(message);
		} else {
			flush();
			rows.push({ kind: "message", message });
		}
	}
	flush();
	return rows;
}
