import { translate } from "@/core/i18n/translate";
import type { Card } from "@/features/channels";
import type { BadgeTone } from "@/shared/ui/badge";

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
export type CardViewModel =
	| {
			readonly kind: "facts@1";
			readonly key: string;
			readonly title: string | null;
			readonly rows: readonly FactsRowViewModel[];
	  }
	| {
			readonly kind: "status@1";
			readonly key: string;
			readonly title: string;
			/** The state in words, e.g. "Working", and its tone. */
			readonly state: string;
			readonly tone: BadgeTone;
			readonly steps: readonly StatusStepViewModel[];
			readonly link: { readonly label: string; readonly url: string } | null;
	  };

/** One step of a status card, its state in words and its tone. */
export interface StatusStepViewModel {
	readonly key: string;
	readonly title: string;
	readonly state: string;
	readonly tone: BadgeTone;
}

export function toCardViewModels(cards: readonly Card[] | undefined): readonly CardViewModel[] {
	const out: CardViewModel[] = [];
	(cards ?? []).forEach((card, index) => {
		const key = `${card.type}@${card.version}`;
		const drawn =
			key === "facts@1"
				? toFactsV1(card.data, `${index}`)
				: key === "status@1"
					? toStatusV1(card.data, `${index}`)
					: null;
		if (drawn) {
			out.push(drawn);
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

// The states of status@1 (StatusCardV1 in the spec) in words, and their tones; steps also have "pending".
const statusStates = {
	working: { label: "card.status.working", tone: "accent" },
	blocked: { label: "card.status.blocked", tone: "warning" },
	done: { label: "card.status.done", tone: "success" },
	failed: { label: "card.status.failed", tone: "danger" },
	pending: { label: "card.status.pending", tone: "neutral" },
} as const;

type StatusState = keyof typeof statusStates;

function isStatusState(value: unknown, allowPending: boolean): value is StatusState {
	return (
		typeof value === "string" &&
		Object.hasOwn(statusStates, value) &&
		(allowPending || value !== "pending")
	);
}

function toStatusV1(data: unknown, key: string): CardViewModel | null {
	if (!isRecord(data) || typeof data.title !== "string" || !isStatusState(data.state, false)) {
		return null;
	}
	const steps: StatusStepViewModel[] = [];
	if (data.steps !== undefined) {
		if (!Array.isArray(data.steps)) {
			return null;
		}
		for (const [index, step] of data.steps.entries()) {
			if (!isRecord(step) || typeof step.title !== "string" || !isStatusState(step.state, true)) {
				return null;
			}
			const state = statusStates[step.state];
			steps.push({
				key: `${index}`,
				title: step.title,
				state: translate(state.label),
				tone: state.tone,
			});
		}
	}
	const link =
		isRecord(data.link) &&
		typeof data.link.label === "string" &&
		typeof data.link.url === "string" &&
		isWebLink(data.link.url)
			? { label: data.link.label, url: data.link.url }
			: null;
	const state = statusStates[data.state];
	return {
		kind: "status@1",
		key,
		title: data.title,
		state: translate(state.label),
		tone: state.tone,
		steps,
		link,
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
