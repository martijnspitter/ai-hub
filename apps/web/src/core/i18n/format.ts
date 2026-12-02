// Locale-aware formatting for values the hub sends (ADR-0019). Use cases call these; views get the result.

const dateTime = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

/** An RFC 3339 timestamp as a date and time in the user's locale and time zone. */
export function formatDateTime(timestamp: string): string {
	const date = new Date(timestamp);
	return Number.isNaN(date.getTime()) ? timestamp : dateTime.format(date);
}
