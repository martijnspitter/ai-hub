/**
 * Orders two RFC 3339 timestamps from the hub (negative: a is earlier). Compares the fraction digit by digit, because
 * the hub sends microseconds and `Date` keeps only milliseconds: two messages in the same millisecond still order.
 */
export function compareTimestamps(a: string, b: string): number {
	const [secondsA, fractionA] = split(a);
	const [secondsB, fractionB] = split(b);
	if (secondsA !== secondsB) {
		return secondsA < secondsB ? -1 : 1;
	}
	return fractionA < fractionB ? -1 : fractionA > fractionB ? 1 : 0;
}

/** Splits into seconds since the epoch and the fraction as nine digits (so string order is numeric order). */
function split(timestamp: string): [number, string] {
	const match = /^(.*?:\d{2})(?:\.(\d+))?(Z|[+-]\d{2}:\d{2})$/.exec(timestamp);
	if (!match) {
		return [Date.parse(timestamp) / 1000, ""];
	}
	const [, base = "", fraction = "", zone = ""] = match;
	return [Date.parse(base + zone) / 1000, fraction.padEnd(9, "0")];
}
