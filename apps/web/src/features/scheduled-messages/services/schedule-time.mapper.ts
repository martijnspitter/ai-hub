import { translate } from "@/core/i18n/translate";
import type {
	ScheduleChoiceId,
	ScheduleChoiceViewModel,
	ScheduleDraft,
} from "../types/scheduled-message.types";

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/** The hub's limits (#309): a message goes out at least a minute from now, at most 30 days. */
export const MIN_AHEAD_MS = MINUTE;
export const MAX_AHEAD_MS = 30 * DAY;

/** The hour the "tomorrow" and "Monday" choices go out at, in the viewer's time zone. */
const MORNING = 9;

const timeFormat = new Intl.DateTimeFormat("en-US", {
	hour: "2-digit",
	minute: "2-digit",
	hourCycle: "h23",
});
const dayFormat = new Intl.DateTimeFormat("en-US", {
	weekday: "short",
	month: "short",
	day: "numeric",
});
const dayWithYearFormat = new Intl.DateTimeFormat("en-US", {
	weekday: "short",
	month: "short",
	day: "numeric",
	year: "numeric",
});

const pad = (value: number) => String(value).padStart(2, "0");

/** The viewer's time zone (`Europe/Amsterdam`): every time here is in it, and the hub stores UTC. */
export function viewerTimeZone(): string {
	return Intl.DateTimeFormat().resolvedOptions().timeZone;
}

/** `YYYY-MM-DD` of a moment in the viewer's time zone: the value of a date field. */
export function toDateInput(at: number): string {
	const date = new Date(at);
	return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

/** `HH:MM` of a moment in the viewer's time zone: the value of a time field. */
export function toTimeInput(at: number): string {
	const date = new Date(at);
	return `${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** A date field's and a time field's values as a moment (the viewer's zone), or null while either is incomplete or not a real time. */
export function fromInputs(date: string, time: string): number | null {
	const day = /^(\d{4})-(\d{2})-(\d{2})$/.exec(date);
	const clock = /^(\d{2}):(\d{2})$/.exec(time);
	if (!day || !clock) {
		return null;
	}
	const [year, month, dayOfMonth] = [Number(day[1]), Number(day[2]), Number(day[3])];
	const [hour, minute] = [Number(clock[1]), Number(clock[2])];
	const at = new Date(year, month - 1, dayOfMonth, hour, minute);
	const real =
		at.getFullYear() === year &&
		at.getMonth() === month - 1 &&
		at.getDate() === dayOfMonth &&
		at.getHours() === hour &&
		at.getMinutes() === minute;
	return real ? at.getTime() : null;
}

/** 09:00 local, `days` days from the day of `now`. */
function morning(now: number, days: number): number {
	const today = new Date(now);
	return new Date(today.getFullYear(), today.getMonth(), today.getDate() + days, MORNING).getTime();
}

/** `at` on the whole minute before it: the picker shows minutes, so "13:30" goes out at 13:30:00, not 13:30:42. */
const wholeMinute = (at: number) => at - (at % MINUTE);

type QuickChoiceId = Exclude<ScheduleChoiceId, "custom">;

/**
 * The quick choices and when each is, in the order shown. "Monday 09:00" is left out when Monday is tomorrow (it
 * would be the same choice twice).
 */
export function quickChoices(now: number): readonly { id: QuickChoiceId; at: number }[] {
	const daysUntilMonday = (8 - new Date(now).getDay()) % 7 || 7;
	return [
		{ id: "inOneHour", at: wholeMinute(now + HOUR) },
		{ id: "inThreeHours", at: wholeMinute(now + 3 * HOUR) },
		{ id: "tomorrow", at: morning(now, 1) },
		...(daysUntilMonday >= 2 ? [{ id: "monday" as const, at: morning(now, daysUntilMonday) }] : []),
	];
}

/** The moment a picker's choice means, or null while nothing (usable) is chosen. */
export function sendAtOf(
	draft: Pick<ScheduleDraft, "choice" | "date" | "time">,
	now: number,
): number | null {
	if (draft.choice === null) {
		return null;
	}
	if (draft.choice === "custom") {
		return fromInputs(draft.date, draft.time);
	}
	return quickChoices(now).find((choice) => choice.id === draft.choice)?.at ?? null;
}

/** A moment in words, in the viewer's zone: `Today at 15:02`, `Tomorrow at 09:00`, `Mon, Dec 14 at 09:00`. */
export function whenOf(at: number, now: number): string {
	const time = timeFormat.format(at);
	const dayOf = (moment: number) => new Date(moment).setHours(0, 0, 0, 0);
	const apart = Math.round((dayOf(at) - dayOf(now)) / DAY);
	if (apart === 0) {
		return translate("scheduled.when.today", { time });
	}
	if (apart === 1) {
		return translate("scheduled.when.tomorrow", { time });
	}
	const sameYear = new Date(at).getFullYear() === new Date(now).getFullYear();
	return translate("scheduled.when.day", {
		day: (sameYear ? dayFormat : dayWithYearFormat).format(at),
		time,
	});
}

/** How far off it is: `in 25 min`, `in 3 h`, `in 4 days`. */
export function relativeOf(at: number, now: number): string {
	const apart = at - now;
	if (apart < MINUTE) {
		return translate("scheduled.relative.moment");
	}
	if (apart < HOUR) {
		return translate("scheduled.relative.minutes", { count: Math.floor(apart / MINUTE) });
	}
	if (apart < 2 * DAY) {
		return translate("scheduled.relative.hours", { count: Math.floor(apart / HOUR) });
	}
	return translate("scheduled.relative.days", { count: Math.floor(apart / DAY) });
}

/**
 * What is wrong with the time chosen: nothing chosen, a date or time left out, too soon or too far. Empty when it is
 * fine. The hub checks again; these are its messages, said before the round trip.
 */
export function timeProblemOf(
	draft: Pick<ScheduleDraft, "choice" | "date" | "time">,
	now: number,
): string {
	if (draft.choice === null) {
		return translate("scheduled.error.choose");
	}
	const at = sendAtOf(draft, now);
	if (at === null) {
		return translate(
			draft.choice === "custom" ? "scheduled.error.incomplete" : "scheduled.error.choose",
		);
	}
	if (at - now < MIN_AHEAD_MS) {
		return translate("scheduled.error.tooSoon");
	}
	if (at - now > MAX_AHEAD_MS) {
		return translate("scheduled.error.tooFar", { latest: whenOf(now + MAX_AHEAD_MS, now) });
	}
	return "";
}

/** The picker's choices with when each is, the chosen one marked. */
export function choicesOf(
	draft: Pick<ScheduleDraft, "choice">,
	now: number,
): readonly ScheduleChoiceViewModel[] {
	return [
		...quickChoices(now).map(({ id, at }) => ({
			id,
			label: translate(`scheduled.choice.${id}` as const),
			when: whenOf(at, now),
			selected: draft.choice === id,
		})),
		{
			id: "custom" as const,
			label: translate("scheduled.choice.custom"),
			when: "",
			selected: draft.choice === "custom",
		},
	];
}
