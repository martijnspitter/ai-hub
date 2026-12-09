import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { toAskContextViewModel } from "@/features/asks";
import type { Card } from "@/features/channels";
import { isKeyOf, isRecord, isStringArray, isWebLink } from "@/shared/lib/guards";
import type {
	ApprovalCardViewModel,
	ApprovalOptionViewModel,
	CardContext,
	CardViewModel,
	FactsRowViewModel,
	HandoffStepViewModel,
} from "../types/card.types";

/** The longest note the hub takes (#406). */
const noteMaxLength = 4000;

const noContext: CardContext = {
	meId: null,
	confirming: null,
	pending: {},
	notes: {},
	details: {},
	expanded: {},
	narrow: false,
};

export function toCardViewModels(
	cards: readonly Card[] | undefined,
	context: CardContext = noContext,
	/** The thread's Overview (`?panel=overview`): where a retired status card leads (#600). */
	overviewHref: string | null = null,
): readonly CardViewModel[] {
	const out: CardViewModel[] = [];
	(cards ?? []).forEach((card, index) => {
		const key = `${card.type}@${card.version}`;
		// The `status@1` card is retired (#548): an agent's is now an update of the Overview. Old ones stay in the
		// thread as one line that leads to it, whatever data they carry.
		const drawn =
			key === "approval@1"
				? toApprovalV1(card.data, `${index}`, context)
				: key === "status@1"
					? { kind: "status@1" as const, key: `${index}`, overviewHref }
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
	"link@1": (data, key) => toLinkV1(data, key),
	"table@1": (data, key) => toTableV1(data, key),
	"chart@1": (data, key) => toChartV1(data, key),
	"handoff@1": (data, key) => toHandoffV1(data, key),
	"external_event@1": (data, key) => toExternalEventV1(data, key),
};

// external_event@1 (ExternalEventCardV1 in the spec): sources, kinds, what happened and the state now, in words.
const externalSources = { github: "card.external.source.github" } as const;

const externalKinds = {
	pull_request: "card.external.kind.pull_request",
	issue: "card.external.kind.issue",
} as const;

const externalChanges = {
	opened: "card.external.change.opened",
	merged: "card.external.change.merged",
	closed: "card.external.change.closed",
	reopened: "card.external.change.reopened",
	"ready for review": "card.external.change.ready",
	"converted to draft": "card.external.change.draft",
} as const;

const externalStates = {
	open: { label: "card.external.state.open", tone: "success" },
	draft: { label: "card.external.state.draft", tone: "neutral" },
	merged: { label: "card.external.state.merged", tone: "accent" },
	closed: { label: "card.external.state.closed", tone: "danger" },
} as const;

/** The card is the hub's own entry; a shape we don't know is left out (the notice's body stands for it). */
function toExternalEventV1(data: unknown, key: string): CardViewModel | null {
	if (
		!isRecord(data) ||
		!isKeyOf(externalSources, data.source) ||
		!isKeyOf(externalKinds, data.kind) ||
		!isKeyOf(externalStates, data.state) ||
		typeof data.repo !== "string" ||
		typeof data.number !== "number" ||
		typeof data.change !== "string"
	) {
		return null;
	}
	const source = translate(externalSources[data.source]);
	const state = externalStates[data.state];
	const withheld = data.title_withheld === true;
	return {
		kind: "external_event@1",
		key,
		source,
		line: translate("card.external.line", {
			source,
			what: translate(externalKinds[data.kind], { item: `${data.repo}#${data.number}` }),
			// A change a newer hub adds is shown as it came.
			change: isKeyOf(externalChanges, data.change)
				? translate(externalChanges[data.change])
				: data.change,
		}),
		state: { label: translate(state.label), tone: state.tone },
		title: !withheld && typeof data.title === "string" && data.title !== "" ? data.title : null,
		withheld: withheld ? translate("card.external.withheld") : null,
		url: typeof data.url === "string" && isWebLink(data.url) ? data.url : null,
	};
}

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

// The fixed answers of approve and wake asks in words; a choice's answers are the asker's own.
const approvalAnswers = {
	approve: "card.approval.approve",
	approve_talk: "card.approval.approve_talk",
	approve_thread: "card.approval.approve_thread",
	deny: "card.approval.deny",
} as const;

const approvalOutcomes = {
	approve: { label: "card.approval.approved", tone: "success" },
	approve_talk: { label: "card.approval.approvedTalk", tone: "success" },
	approve_thread: { label: "card.approval.approvedThread", tone: "success" },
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
	// Only while it is open: once the card says answered, its own status says so.
	const pendingAnswer = data.state === "open" ? (context.pending[askId] ?? null) : null;
	const options: ApprovalOptionViewModel[] =
		mayAnswer && pendingAnswer === null
			? (data.options as readonly Record<string, unknown>[]).map((o, index) => ({
					answer: o.answer as string,
					label: words(o.answer as string),
					variant: index === 0 ? "primary" : "secondary",
					confirm: o.confirm === true,
				}))
			: [];
	const noted = context.notes[askId];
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
		status:
			pendingAnswer === null
				? status
				: translate("card.approval.pending", { answer: words(pendingAnswer) }),
		confirming:
			mayAnswer && waiting !== null
				? translate("card.approval.confirm", { answer: words(waiting) })
				: null,
		// Only a choice or approve ask takes a note: the hub refuses it on the others (`note_not_allowed`).
		note:
			mayAnswer && pendingAnswer === null && (kind === "choice" || kind === "approve")
				? { open: noted?.open ?? false, text: noted?.text ?? "", maxLength: noteMaxLength }
				: null,
		askContext: toAskContextViewModel(
			askId,
			context.details[askId],
			{
				expanded: context.expanded[askId] === true && pendingAnswer === null,
				narrow: context.narrow,
			},
			words,
		),
	};
}

// handoff@1 states (HandoffCardV1 in the spec) in words with their tones, and the steps they pass.
const handoffStates = {
	requested: {
		label: "card.handoff.requested",
		step: "card.handoff.step.requested",
		tone: "accent",
	},
	accepted: { label: "card.handoff.accepted", step: "card.handoff.step.accepted", tone: "accent" },
	declined: { label: "card.handoff.declined", step: "card.handoff.step.declined", tone: "danger" },
	working: { label: "card.handoff.working", step: "card.handoff.step.working", tone: "accent" },
	done: { label: "card.handoff.done", step: "card.handoff.step.done", tone: "success" },
	failed: { label: "card.handoff.failed", step: "card.handoff.step.failed", tone: "danger" },
} as const;

const handoffModes = { work: "card.handoff.mode.work", talk: "card.handoff.mode.talk" } as const;

/** The steps a handoff has passed, from requested to its end. */
const handoffPath = ["requested", "accepted", "working", "done"] as const;

function handoffSteps(state: keyof typeof handoffStates): readonly HandoffStepViewModel[] {
	const step = (name: keyof typeof handoffStates, status: HandoffStepViewModel["status"]) => ({
		key: name,
		label: translate(handoffStates[name].step),
		status,
	});
	switch (state) {
		case "declined":
			return [step("requested", "done"), step("declined", "failed")];
		case "failed":
			return [
				step("requested", "done"),
				step("accepted", "done"),
				step("working", "done"),
				step("failed", "failed"),
			];
		case "done":
			return handoffPath.map((name) => step(name, "done"));
		default: {
			const at = handoffPath.indexOf(state);
			return handoffPath.map((name, index) =>
				step(name, index < at ? "done" : index === at ? "current" : "pending"),
			);
		}
	}
}

function isHandoffActor(value: unknown): value is { display_name: string } {
	return isRecord(value) && typeof value.display_name === "string";
}

function toHandoffV1(data: unknown, key: string): CardViewModel | null {
	if (
		!isRecord(data) ||
		typeof data.handoff_id !== "string" ||
		!isKeyOf(handoffStates, data.state) ||
		typeof data.what !== "string" ||
		!isHandoffActor(data.requester) ||
		!isHandoffActor(data.agent)
	) {
		return null;
	}
	const state = handoffStates[data.state];
	return {
		kind: "handoff@1",
		key,
		handoffId: data.handoff_id,
		state: { label: translate(state.label), tone: state.tone },
		title: translate("card.handoff.asks", {
			requester: data.requester.display_name,
			agent: data.agent.display_name,
		}),
		what: data.what,
		repo:
			typeof data.repo === "string" && data.repo !== ""
				? translate("card.handoff.repo", { repo: data.repo })
				: null,
		mode: isKeyOf(handoffModes, data.mode) ? translate(handoffModes[data.mode]) : null,
		steps: handoffSteps(data.state),
		summary: typeof data.summary === "string" && data.summary !== "" ? data.summary : null,
		pullRequest: typeof data.pr_url === "string" && isWebLink(data.pr_url) ? data.pr_url : null,
	};
}

/** The ids of the asks the `approval@1` cards among these carry (#621), once each, in order. */
export function approvalAskIds(cards: readonly Card[] | undefined): string[] {
	const ids: string[] = [];
	for (const card of cards ?? []) {
		const askId =
			card.type === "approval" && card.version === 1
				? (card.data as { readonly ask_id?: unknown }).ask_id
				: undefined;
		if (typeof askId === "string") {
			ids.push(askId);
		}
	}
	return ids;
}
