import type { components } from "@/shared/api/schema.gen";
import type { OverviewReference } from "../types/reference.types";

/** A `ThreadReference` of the API as the app holds it. */
export function toOverviewReference(
	r: components["schemas"]["ThreadReference"],
): OverviewReference {
	return {
		kind: r.kind,
		repo: r.repo,
		number: r.number,
		url: r.url,
		label: r.label,
		title: r.title ?? null,
		state: r.state,
		source: r.source ?? null,
		author: r.author ?? null,
		reviewers: r.reviewers ?? [],
		withheld: r.withheld ?? [],
		linkedBy: r.linked_by ?? null,
		provider: r.provider ?? null,
		status: r.status ?? null,
		assignee: r.assignee ?? null,
		priority: r.priority ?? null,
		ci: r.ci
			? { state: r.ci.state, done: r.ci.done, total: r.ci.total, failed: r.ci.failed }
			: null,
	};
}
