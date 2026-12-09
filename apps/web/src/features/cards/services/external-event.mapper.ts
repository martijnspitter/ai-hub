import { translate } from "@/core/i18n/translate";
import { isKeyOf, isRecord, isWebLink } from "@/shared/lib/guards";
import type { BadgeTone } from "@/shared/ui/badge";
import type { CardViewModel } from "../types/card.types";

// external_event@1 (ExternalEventCardV1 in the spec): sources, kinds, what happened and the state now, in words.
const externalSources = {
	github: "card.external.source.github",
	linear: "card.external.source.linear",
} as const;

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

/** The hub's CI changes (#424): `CI failed`, `CI passed`. */
const ciChanges = { "CI failed": "failed", "CI passed": "passed" } as const;

/**
 * A finished CI of a pull request (#646): the line says which pull request, the pill says how it came out. The counts
 * are in the notice's text ("CI failed on acme/web-app#812: 2 of 5 checks failed", "…: 5 checks"); a text that doesn't
 * say leaves the pill with the outcome alone.
 */
function ciEvent(outcome: "failed" | "passed", item: string, body: string) {
	const source = translate("card.external.source.github");
	if (outcome === "failed") {
		const counts = /(\d+) of (\d+) checks? failed/.exec(body);
		return {
			line: translate("card.external.line.ci.failed", { source, item }),
			state: {
				label: counts
					? translate("card.external.ci.failedOf", {
							failed: counts[1] ?? "",
							total: counts[2] ?? "",
						})
					: translate("card.external.ci.failed"),
				tone: "danger" as const,
			},
			comment: null,
		};
	}
	const total = /: (\d+) checks?\b/.exec(body)?.[1];
	return {
		line: translate("card.external.line.ci.passed", { source, item }),
		state: {
			label: total
				? translate("card.external.ci.passedOf", { total })
				: translate("card.external.ci.passed"),
			tone: "success" as const,
		},
		comment: null,
	};
}

const text = (value: unknown): string | null =>
	typeof value === "string" && value !== "" ? value : null;

/**
 * A Linear entry (ADR-0037 decision 13, #643): a status change (`change` is the new status, the team's own word, shown
 * as the pill: "Linear · ENG-1234 → In progress") or a comment (its author and text, which the card holds in full; an
 * edit changes the entry in place). The words are the outside system's: data, never instructions, never markup.
 */
function linearEvent(data: Record<string, unknown>) {
	const item = `${String(data.repo)}-${String(data.number)}`;
	const source = translate("card.external.source.linear");
	const commented = text(data.comment_id) !== null;
	if (!commented) {
		const status = text(data.status) ?? String(data.change);
		const tone: BadgeTone = data.state === "open" ? "accent" : "neutral";
		return {
			line: translate("card.external.line.linear", { source, item, change: status }),
			state: { label: status, tone },
			comment: null,
		};
	}
	const author = text(data.author);
	const withheld = data.body_withheld === true;
	return {
		line: author
			? translate("card.external.line.linear.commentBy", { source, item, author })
			: translate("card.external.line.linear.comment", { source, item }),
		state: null,
		comment: {
			body: withheld ? null : text(data.body),
			withheld: withheld ? translate("card.external.withheld") : null,
			edited: data.edited === true ? translate("card.external.edited") : null,
		},
	};
}

/** The card is the hub's own entry; a shape we don't know is left out (the notice's body stands for it). */
export function toExternalEventV1(data: unknown, key: string, body = ""): CardViewModel | null {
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
	const linear = data.source === "linear";
	const itemName = `${data.repo}#${data.number}`;
	const drawn = linear
		? linearEvent(data)
		: isKeyOf(ciChanges, data.change) && data.kind === "pull_request"
			? ciEvent(ciChanges[data.change], itemName, body)
			: {
					line: translate("card.external.line", {
						source,
						what: translate(externalKinds[data.kind], { item: `${data.repo}#${data.number}` }),
						// A change a newer hub adds is shown as it came.
						change: isKeyOf(externalChanges, data.change)
							? translate(externalChanges[data.change])
							: data.change,
					}),
					state: { label: translate(state.label), tone: state.tone },
					comment: null,
				};
	return {
		kind: "external_event@1",
		key,
		source,
		icon: linear ? "issue" : "pullRequest",
		...drawn,
		title: !withheld && typeof data.title === "string" && data.title !== "" ? data.title : null,
		withheld: withheld ? translate("card.external.withheld") : null,
		url: typeof data.url === "string" && isWebLink(data.url) ? data.url : null,
	};
}
