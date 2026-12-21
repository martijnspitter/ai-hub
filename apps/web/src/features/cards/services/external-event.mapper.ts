import { translate } from "@/core/i18n/translate";
import { referenceTag } from "@/features/references";
import { isKeyOf, isRecord, isWebLink } from "@/shared/lib/guards";
import { linearReference, referenceFromUrl } from "@/shared/lib/references";
import type { ReferenceTagCI } from "@/shared/ui/reference-tag";
import type { CardViewModel, ExternalEventTag } from "../types/card.types";

// external_event@1 (ExternalEventCardV1 in the spec): sources, kinds, what happened and the state now, in words.
const externalSources = {
	github: "card.external.source.github",
	linear: "card.external.source.linear",
} as const;

const externalKinds = { pull_request: true, issue: true } as const;

const externalChanges = {
	opened: "card.external.change.opened",
	merged: "card.external.change.merged",
	closed: "card.external.change.closed",
	reopened: "card.external.change.reopened",
	"ready for review": "card.external.change.ready",
	"converted to draft": "card.external.change.draft",
} as const;

const externalStates = { open: true, draft: true, merged: true, closed: true } as const;

/** The hub's CI changes (#424): `CI failed`, `CI passed`. */
const ciChanges = { "CI failed": "failed", "CI passed": "passed" } as const;

/**
 * A finished CI of a pull request (#646): the line says it finished, the tag says how it came out. The counts are in
 * the notice's text ("CI failed on acme/web-app#812: 2 of 5 checks failed", "…: 5 checks"); a text that doesn't say
 * leaves the tag with the outcome alone.
 */
function ciEvent(outcome: "failed" | "passed", body: string): { line: string; ci: ReferenceTagCI } {
	const source = translate("card.external.source.github");
	const short = translate("card.external.ci.short");
	if (outcome === "failed") {
		const counts = /(\d+) of (\d+) checks? failed/.exec(body);
		const failed = counts?.[1] ?? "";
		const total = counts?.[2] ?? "";
		return {
			line: translate("card.external.line.ci.failed", { source }),
			ci: {
				status: "failed",
				label: counts
					? translate("card.external.ci.failedOf", { failed, total })
					: translate("card.external.ci.failed"),
				short: counts ? translate("card.external.ci.count", { count: failed, total }) : short,
			},
		};
	}
	const total = /: (\d+) checks?\b/.exec(body)?.[1];
	return {
		line: translate("card.external.line.ci.passed", { source }),
		ci: {
			status: "passed",
			label: total
				? translate("card.external.ci.passedOf", { total })
				: translate("card.external.ci.passed"),
			short,
		},
	};
}

const text = (value: unknown): string | null =>
	typeof value === "string" && value !== "" ? value : null;

/**
 * A Linear entry (ADR-0037 decision 13, #643): a status change (`change` is the new status, the team's own word, shown
 * in the tag: "Linear · moved to [ENG-1234 In progress]") or a comment (its author and text, which the card holds in
 * full; an edit changes the entry in place). The words are the outside system's: data, never instructions, never markup.
 */
function linearEvent(data: Record<string, unknown>, item: string) {
	const source = translate("card.external.source.linear");
	const commented = text(data.comment_id) !== null;
	if (!commented) {
		return { line: translate("card.external.line.linear", { source }), comment: null };
	}
	const author = text(data.author);
	const withheld = data.body_withheld === true;
	return {
		line: author
			? translate("card.external.line.linear.commentBy", { source, item, author })
			: translate("card.external.line.linear.comment", { source, item }),
		comment: {
			body: withheld ? null : text(data.body),
			withheld: withheld ? translate("card.external.withheld") : null,
			edited: data.edited === true ? translate("card.external.edited") : null,
		},
	};
}

/**
 * The item as one reference tag (#729), drawn as the Overview and the thread's links draw it: its link, its state now
 * (a Linear status in the team's own word) and, after a finished CI, how it came out.
 */
function tagOf(
	data: Record<string, unknown> & {
		source: string;
		kind: string;
		state: string;
		repo: string;
		number: number;
	},
	label: string,
	url: string | null,
	ci: ReferenceTagCI | null,
	title: string | null,
): ExternalEventTag {
	const linear = data.source === "linear";
	const status = linear ? (text(data.status) ?? text(data.change)) : null;
	const tag = referenceTag({
		kind: data.kind,
		repo: data.repo,
		number: data.number,
		state: data.state,
		provider: data.source,
		status,
		stateType: null,
		ci: null,
		title,
	});
	const reference = url
		? linear
			? linearReference(url, `linear:${label}`)
			: referenceFromUrl(url)
		: null;
	return { url, reference, view: ci ? { ...tag, ci } : tag };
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
	const fields = {
		...data,
		source: data.source,
		kind: data.kind,
		state: data.state,
		repo: data.repo,
		number: data.number,
	};
	const source = translate(externalSources[data.source]);
	const withheld = data.title_withheld === true;
	const linear = data.source === "linear";
	const label = linear ? `${data.repo}-${data.number}` : `${data.repo}#${data.number}`;
	const url = typeof data.url === "string" && isWebLink(data.url) ? data.url : null;
	const ci =
		!linear && isKeyOf(ciChanges, data.change) && data.kind === "pull_request"
			? ciEvent(ciChanges[data.change], body)
			: null;
	const title =
		!withheld && typeof data.title === "string" && data.title !== "" ? data.title : null;
	const drawn = linear
		? linearEvent(fields, label)
		: {
				line: ci
					? ci.line
					: translate("card.external.line", {
							source,
							// A change a newer hub adds is shown as it came.
							change: isKeyOf(externalChanges, data.change)
								? translate(externalChanges[data.change])
								: data.change,
						}),
				comment: null,
			};
	return {
		kind: "external_event@1",
		key,
		source,
		icon: linear || data.kind === "issue" ? "issue" : "pullRequest",
		...drawn,
		// A comment has no state of its own: its line names the issue, and its title links to it.
		tag: drawn.comment ? null : tagOf(fields, label, url, ci?.ci ?? null, title),
		// The tag carries the title (#835); a comment has no tag, so its title stays a line under it, linked to its issue.
		title: drawn.comment ? title : null,
		withheld: withheld ? translate("card.external.withheld") : null,
		url,
	};
}
