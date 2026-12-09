import { itemKey } from "@/shared/lib/references";
import type { LinkedItemChanged, OverviewReference } from "../types/reference.types";

/**
 * The thread's references after a linked item changed: the one it names takes the new state, title, author,
 * reviewers and withheld fields (the event carries them whole), a reference the Overview doesn't have yet is added.
 * A Linear issue also takes its status, assignee and priority. A title left empty because it held a secret doesn't wipe the one we show: `withheld` says why instead.
 */
export function withLinkedItemChange(
	references: readonly OverviewReference[],
	change: LinkedItemChanged,
): readonly OverviewReference[] {
	const key = itemKey(change.repository, change.number);
	const withheld = change.withheld ?? [];
	const linear = change.source === "linear";
	const apply = (before: OverviewReference | undefined): OverviewReference => ({
		kind: change.kind,
		repo: before?.repo ?? change.repository,
		number: change.number,
		url: change.url || before?.url || "",
		label:
			before?.label ??
			(linear ? `${change.repository}-${change.number}` : `${change.repository}#${change.number}`),
		title: withheld.includes("title") ? null : change.title || (before?.title ?? null),
		state: change.state,
		source: "webhook",
		author: change.author || null,
		reviewers: change.reviewers ?? [],
		withheld,
		linkedBy: before?.linkedBy ?? null,
		provider: change.source,
		status: change.status || null,
		assignee: change.assignee || null,
		priority: change.priority || null,
	});
	const at = references.findIndex((r) => itemKey(r.repo, r.number) === key);
	if (at < 0) {
		return [...references, apply(undefined)];
	}
	return references.map((r, i) => (i === at ? apply(r) : r));
}

/**
 * The thread's references after a member unlinked a Linear issue (`thread.issue_unlinked`, #643): the issue is gone
 * from the Overview and from the pills beside keys in its messages. Anything else is left as it is.
 */
export function withoutLinkedIssue(
	references: readonly OverviewReference[],
	issue: string,
): readonly OverviewReference[] {
	const key = issue.toUpperCase();
	return references.filter((r) => !(r.provider === "linear" && r.label.toUpperCase() === key));
}
