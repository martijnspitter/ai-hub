import { formatDateTime } from "@/core/i18n/format";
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
			readonly kind: "link@1";
			readonly key: string;
			/** What it is in words, e.g. "Pull request". */
			readonly linkKind: string;
			/** e.g. "acme/web-app#42"; empty when the card doesn't say. */
			readonly where: string;
			readonly title: string;
			readonly url: string;
			readonly state: { readonly label: string; readonly tone: BadgeTone } | null;
	  }
	| {
			readonly kind: "table@1";
			readonly key: string;
			readonly caption: string | null;
			readonly columns: readonly string[];
			readonly rows: readonly { readonly key: string; readonly cells: readonly string[] }[];
	  }
	| {
			readonly kind: "chart@1";
			readonly key: string;
			readonly title: string | null;
			readonly summary: string;
			/** The Vega-Lite spec as JSON, checked again (inline data only) when it is drawn. */
			readonly spec: string;
	  }
	| ApprovalCardViewModel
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

/**
 * The `approval@1` card (#90): an ask the hub shows with buttons. Buttons only for the people asked while it is open
 * (the hub decides again when one is pressed); an answer that can't be undone asks for a confirmation first.
 */
export interface ApprovalCardViewModel {
	readonly kind: "approval@1";
	readonly key: string;
	readonly askId: string;
	/** "Waiting for an answer", "Approved", "Expired"… and its tone. */
	readonly state: { readonly label: string; readonly tone: BadgeTone };
	/** "Anna's agent asks Anna". */
	readonly asked: string;
	/** What happens: the asker's words ("Anna's agent says: …"), or the hub's for a wake-up; null without. */
	readonly consequence: string | null;
	/** The answer buttons, for you only while it is open; empty otherwise. */
	readonly options: readonly ApprovalOptionViewModel[];
	/** Open: who it waits for and until when; answered: who answered what, when; expired: that nobody did. */
	readonly status: string;
	/** The answer waiting for your confirmation, as a question; null when none is. */
	readonly confirming: string | null;
}

export interface ApprovalOptionViewModel {
	readonly answer: string;
	readonly label: string;
	readonly variant: "primary" | "secondary";
	/** It can't be undone: pressing it asks for a confirmation first. */
	readonly confirm: boolean;
}

/** What an approval card's buttons call: answer (or ask to confirm first), confirm, or cancel the confirmation. */
export interface ApprovalHandlers {
	readonly onAnswer: (askId: string, answer: string, confirm: boolean) => void;
	readonly onConfirmAnswer: () => void;
	readonly onCancelAnswer: () => void;
}

/** What drawing cards needs beyond their data: who is looking, and an answer waiting for confirmation. */
export interface CardContext {
	readonly meId: string | null;
	readonly confirming: { readonly askId: string; readonly answer: string } | null;
}

const noContext: CardContext = { meId: null, confirming: null };

export function toCardViewModels(
	cards: readonly Card[] | undefined,
	context: CardContext = noContext,
): readonly CardViewModel[] {
	const out: CardViewModel[] = [];
	(cards ?? []).forEach((card, index) => {
		const key = `${card.type}@${card.version}`;
		const drawn =
			key === "approval@1"
				? toApprovalV1(card.data, `${index}`, context)
				: (drawers[key]?.(card.data, `${index}`) ?? null);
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

const drawers: Readonly<Record<string, (data: unknown, key: string) => CardViewModel | null>> = {
	"facts@1": (data, key) => toFactsV1(data, key),
	"status@1": (data, key) => toStatusV1(data, key),
	"link@1": (data, key) => toLinkV1(data, key),
	"table@1": (data, key) => toTableV1(data, key),
	"chart@1": (data, key) => toChartV1(data, key),
};

// link@1 kinds and states (LinkCardV1 in the spec) in words; states with their tones.
const linkKinds = {
	pull_request: "card.link.pull_request",
	issue: "card.link.issue",
	commit: "card.link.commit",
	deploy: "card.link.deploy",
} as const;

const linkStates = {
	open: { label: "card.link.open", tone: "accent" },
	draft: { label: "card.link.draft", tone: "neutral" },
	merged: { label: "card.link.merged", tone: "success" },
	closed: { label: "card.link.closed", tone: "neutral" },
	pending: { label: "card.link.pending", tone: "neutral" },
	running: { label: "card.link.running", tone: "accent" },
	succeeded: { label: "card.link.succeeded", tone: "success" },
	failed: { label: "card.link.failed", tone: "danger" },
} as const;

function isKeyOf<T extends object>(record: T, value: unknown): value is keyof T {
	return typeof value === "string" && Object.hasOwn(record, value);
}

function toLinkV1(data: unknown, key: string): CardViewModel | null {
	if (
		!isRecord(data) ||
		!isKeyOf(linkKinds, data.kind) ||
		typeof data.title !== "string" ||
		typeof data.url !== "string" ||
		!isWebLink(data.url)
	) {
		return null;
	}
	const repo = typeof data.repo === "string" ? data.repo : "";
	const number = typeof data.number === "number" ? `#${data.number}` : "";
	const state = isKeyOf(linkStates, data.state) ? linkStates[data.state] : null;
	return {
		kind: "link@1",
		key,
		linkKind: translate(linkKinds[data.kind]),
		where: `${repo}${number}`,
		title: data.title,
		url: data.url,
		state: state ? { label: translate(state.label), tone: state.tone } : null,
	};
}

function toTableV1(data: unknown, key: string): CardViewModel | null {
	if (
		!isRecord(data) ||
		!isStringArray(data.columns) ||
		!Array.isArray(data.rows) ||
		!data.rows.every((row) => isStringArray(row))
	) {
		return null;
	}
	const columns = data.columns;
	return {
		kind: "table@1",
		key,
		caption: typeof data.caption === "string" && data.caption !== "" ? data.caption : null,
		columns,
		rows: (data.rows as string[][]).map((cells, index) => ({
			key: `${index}`,
			cells: columns.map((_, column) => cells[column] ?? ""),
		})),
	};
}

function toChartV1(data: unknown, key: string): CardViewModel | null {
	if (!isRecord(data) || typeof data.summary !== "string" || !isRecord(data.spec)) {
		return null;
	}
	return {
		kind: "chart@1",
		key,
		title: typeof data.title === "string" && data.title !== "" ? data.title : null,
		summary: data.summary,
		spec: JSON.stringify(data.spec),
	};
}

function isStringArray(value: unknown): value is string[] {
	return Array.isArray(value) && value.every((item) => typeof item === "string");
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

// The fixed answers of approve and wake asks in words; a choice's answers are the asker's own.
const approvalAnswers = {
	approve: "card.approval.approve",
	approve_talk: "card.approval.approve_talk",
	deny: "card.approval.deny",
} as const;

const approvalOutcomes = {
	approve: { label: "card.approval.approved", tone: "success" },
	approve_talk: { label: "card.approval.approvedTalk", tone: "success" },
	deny: { label: "card.approval.denied", tone: "danger" },
} as const;

interface ApprovalActor {
	readonly id: string;
	readonly display_name: string;
}

function isApprovalActor(value: unknown): value is ApprovalActor {
	return isRecord(value) && typeof value.id === "string" && typeof value.display_name === "string";
}

function toApprovalV1(data: unknown, key: string, context: CardContext): CardViewModel | null {
	if (
		!isRecord(data) ||
		typeof data.ask_id !== "string" ||
		(data.kind !== "approve" && data.kind !== "choice" && data.kind !== "wake") ||
		(data.state !== "open" && data.state !== "answered" && data.state !== "expired") ||
		!isApprovalActor(data.asked_by) ||
		!Array.isArray(data.asked_for) ||
		!data.asked_for.every(isApprovalActor) ||
		!Array.isArray(data.options) ||
		!data.options.every((o) => isRecord(o) && typeof o.answer === "string")
	) {
		return null;
	}
	const askId = data.ask_id;
	const kind = data.kind;
	const askedBy = data.asked_by;
	const askedFor = data.asked_for as readonly ApprovalActor[];
	const words = (answer: string) =>
		kind !== "choice" && isKeyOf(approvalAnswers, answer)
			? translate(approvalAnswers[answer])
			: answer;
	const people = askedFor.map((p) => p.display_name).join(", ");
	const consequence =
		typeof data.consequence === "string" && data.consequence !== "" ? data.consequence : null;

	let state: ApprovalCardViewModel["state"];
	let status: string;
	const answer = typeof data.answer === "string" ? data.answer : "";
	switch (data.state) {
		case "open":
			state = { label: translate("card.approval.open"), tone: "accent" };
			status =
				typeof data.expires_at === "string"
					? translate("card.approval.waitingUntil", {
							people,
							time: formatDateTime(data.expires_at),
						})
					: translate("card.approval.waiting", { people });
			break;
		case "answered": {
			const outcome =
				kind !== "choice" && isKeyOf(approvalOutcomes, answer) ? approvalOutcomes[answer] : null;
			state = outcome
				? { label: translate(outcome.label), tone: outcome.tone }
				: { label: translate("card.approval.answered"), tone: "success" };
			status = translate("card.approval.answeredBy", {
				answer: outcome ? translate(outcome.label) : translate("card.approval.chose", { answer }),
				name: isApprovalActor(data.answered_by) ? data.answered_by.display_name : "",
				time: typeof data.answered_at === "string" ? formatDateTime(data.answered_at) : "",
			});
			break;
		}
		default:
			state = { label: translate("card.approval.expired"), tone: "neutral" };
			status = translate("card.approval.noAnswer");
	}

	const mayAnswer =
		data.state === "open" && context.meId !== null && askedFor.some((p) => p.id === context.meId);
	const options: ApprovalOptionViewModel[] = mayAnswer
		? (data.options as readonly Record<string, unknown>[]).map((o, index) => ({
				answer: o.answer as string,
				label: words(o.answer as string),
				variant: index === 0 ? "primary" : "secondary",
				confirm: o.confirm === true,
			}))
		: [];
	const waiting = context.confirming?.askId === askId ? context.confirming.answer : null;
	return {
		kind: "approval@1",
		key,
		askId,
		state,
		asked: translate("card.approval.asks", { asker: askedBy.display_name, people }),
		consequence:
			consequence === null
				? null
				: kind === "wake"
					? translate("card.approval.whatHappens", { text: consequence })
					: translate("card.approval.says", { name: askedBy.display_name, text: consequence }),
		options,
		status,
		confirming:
			mayAnswer && waiting !== null
				? translate("card.approval.confirm", { answer: words(waiting) })
				: null,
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
