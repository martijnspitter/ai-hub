// The search box's syntax (the hub's `search` operation, packages/api/openapi.yaml): words, "phrases", -excluded, `a or b`
// and operators `in:#dev`, `from:@anna`, `after:2026-12-01`, `before:2026-12-31`, `is:open`, `has:card`. The hub parses
// it for real; the app only needs to show the operators as chips and take one out of the text again. Pure.

export const searchOperators = ["in", "from", "after", "before", "is", "has"] as const;
export type SearchOperator = (typeof searchOperators)[number];

export interface SearchChip {
	readonly operator: SearchOperator;
	/** What follows the colon: `#dev`, `@anna/agent`, `2026-12-01`. */
	readonly value: string;
	/** The token as typed, `in:#dev`. */
	readonly raw: string;
	/** Where the token sits in the query, to take it out again. */
	readonly start: number;
	readonly end: number;
}

export interface ParsedSearch {
	/** The words, phrases and exclusions that are left once the operators are taken out. */
	readonly text: string;
	readonly chips: readonly SearchChip[];
}

const operatorToken = new RegExp(`^(${searchOperators.join("|")}):(\\S+)$`, "i");

/** Splits a query into its operators (as chips) and the rest. A quoted phrase is never an operator. */
export function parseSearchQuery(query: string): ParsedSearch {
	const chips: SearchChip[] = [];
	const words: string[] = [];
	let index = 0;
	while (index < query.length) {
		if (/\s/.test(query.charAt(index))) {
			index++;
			continue;
		}
		const start = index;
		const quote = query.startsWith('"', index)
			? index
			: query.startsWith('-"', index)
				? index + 1
				: -1;
		if (quote >= 0) {
			const close = query.indexOf('"', quote + 1);
			index = close < 0 ? query.length : close + 1;
			words.push(query.slice(start, index));
			continue;
		}
		while (index < query.length && !/\s/.test(query.charAt(index))) {
			index++;
		}
		const token = query.slice(start, index);
		const match = operatorToken.exec(token);
		if (match) {
			chips.push({
				operator: (match[1] ?? "").toLowerCase() as SearchOperator,
				value: match[2] ?? "",
				raw: token,
				start,
				end: index,
			});
		} else {
			words.push(token);
		}
	}
	return { text: words.join(" "), chips };
}

/** The query without one of its chips. */
export function removeSearchChip(query: string, chip: SearchChip): string {
	return `${query.slice(0, chip.start)} ${query.slice(chip.end)}`.replace(/\s+/g, " ").trim();
}
