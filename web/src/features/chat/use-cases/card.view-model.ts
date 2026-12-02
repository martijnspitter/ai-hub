import type { Card } from "@/features/channels";

/** One labelled value of a facts card; `link` is an http(s) URL or null. */
export interface FactsRowViewModel {
	readonly key: string;
	readonly label: string;
	readonly value: string;
	readonly link: string | null;
}

/**
 * The cards this client draws, by catalog entry (ADR-0026). A card whose type@version it doesn't know, or whose data
 * doesn't have the expected shape, isn't listed: the message body stands for it.
 */
export type CardViewModel = {
	readonly kind: "facts@1";
	readonly key: string;
	readonly title: string | null;
	readonly rows: readonly FactsRowViewModel[];
};

export function toCardViewModels(cards: readonly Card[] | undefined): readonly CardViewModel[] {
	const out: CardViewModel[] = [];
	(cards ?? []).forEach((card, index) => {
		const key = `${card.type}@${card.version}`;
		if (key === "facts@1") {
			const facts = toFactsV1(card.data, `${index}`);
			if (facts) {
				out.push(facts);
			}
		}
	});
	return out;
}

function toFactsV1(data: unknown, key: string): CardViewModel | null {
	if (!isRecord(data) || !Array.isArray(data.rows)) {
		return null;
	}
	const rows: FactsRowViewModel[] = [];
	for (const [index, row] of data.rows.entries()) {
		if (!isRecord(row) || typeof row.label !== "string" || typeof row.value !== "string") {
			return null;
		}
		rows.push({
			key: `${index}`,
			label: row.label,
			value: row.value,
			link: typeof row.link === "string" && isWebLink(row.link) ? row.link : null,
		});
	}
	return {
		kind: "facts@1",
		key,
		title: typeof data.title === "string" && data.title !== "" ? data.title : null,
		rows,
	};
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === "object" && value !== null && !Array.isArray(value);
}

/** Only http(s) links are drawn: the hub refuses others, and a card never carries code to run. */
function isWebLink(value: string): boolean {
	try {
		const url = new URL(value);
		return url.protocol === "http:" || url.protocol === "https:";
	} catch {
		return false;
	}
}
