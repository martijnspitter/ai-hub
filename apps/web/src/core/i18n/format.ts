// Locale-aware formatting for values the hub sends (ADR-0019). Use cases call these; views get the result.

const dateTime = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

/** An RFC 3339 timestamp as a date and time in the user's locale and time zone. */
export function formatDateTime(timestamp: string): string {
	const date = new Date(timestamp);
	return Number.isNaN(date.getTime()) ? timestamp : dateTime.format(date);
}

const relative = new Intl.RelativeTimeFormat(undefined, { numeric: "auto" });
const units: readonly [Intl.RelativeTimeFormatUnit, number][] = [
	["day", 86_400_000],
	["hour", 3_600_000],
	["minute", 60_000],
];

/** An RFC 3339 timestamp as "2 hours ago" in the user's locale, against `now` (milliseconds since the epoch). */
export function formatRelative(timestamp: string, now: number): string {
	const at = new Date(timestamp).getTime();
	if (Number.isNaN(at)) {
		return timestamp;
	}
	const diff = at - now;
	for (const [unit, size] of units) {
		if (Math.abs(diff) >= size) {
			return relative.format(Math.trunc(diff / size), unit);
		}
	}
	return relative.format(0, "second");
}
