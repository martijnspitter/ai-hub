// Narrowing helpers for data of an unknown shape (a card's data, a payload).

export function isKeyOf<T extends object>(record: T, value: unknown): value is keyof T {
	return typeof value === "string" && Object.hasOwn(record, value);
}

export function isStringArray(value: unknown): value is string[] {
	return Array.isArray(value) && value.every((item) => typeof item === "string");
}

export function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === "object" && value !== null && !Array.isArray(value);
}

/** Only http(s) links are drawn: the hub refuses others, and a card never carries code to run. */
export function isWebLink(value: string): boolean {
	try {
		const url = new URL(value);
		return url.protocol === "http:" || url.protocol === "https:";
	} catch {
		return false;
	}
}
