import { translate } from "@/core/i18n/translate";
import type { DiffCollapseReason, DiffFileStatus, DiffSourceKind } from "@/features/diffs";
import { signed, toStatus } from "@/features/diffs";
import { isKeyOf, isRecord } from "@/shared/lib/guards";
import { panelValue, withPanel } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";
import type { DiffCardData, DiffCardViewModel } from "../types/diff-card.types";

const statuses: Readonly<Record<DiffFileStatus, true>> = {
	added: true,
	modified: true,
	deleted: true,
	renamed: true,
};
const sources: Readonly<Record<DiffSourceKind, true>> = {
	pr: true,
	commit: true,
	worktree: true,
	range: true,
	proposal: true,
};
const reasons: Readonly<Record<DiffCollapseReason, true>> = {
	generated: true,
	lockfile: true,
	binary: true,
	large: true,
	excluded: true,
	withheld: true,
};

const count = (value: unknown): number =>
	typeof value === "number" && Number.isFinite(value) && value >= 0 ? value : 0;

/**
 * The data of a `diff@1` card (docs/design/diff-view.md §4: "id, source, counts, the first files"), or null when it
 * isn't one. The card is the summary and the way in; the hunks are in the artifact, never in the card.
 */
export function toDiffCardData(data: unknown): DiffCardData | null {
	if (
		!isRecord(data) ||
		typeof data.id !== "string" ||
		!isRecord(data.source) ||
		!isKeyOf(sources, data.source.kind) ||
		!isRecord(data.stats) ||
		!Array.isArray(data.files)
	) {
		return null;
	}
	const files: DiffCardData["files"][number][] = [];
	for (const file of data.files) {
		if (!isRecord(file) || typeof file.path !== "string" || !isKeyOf(statuses, file.status)) {
			return null;
		}
		files.push({
			path: file.path,
			status: file.status,
			additions: count(file.additions),
			deletions: count(file.deletions),
			collapsed: isKeyOf(reasons, file.collapsed) ? file.collapsed : null,
		});
	}
	const base = isRecord(data.base) ? data.base : {};
	return {
		id: data.id,
		title: typeof data.title === "string" ? data.title : "",
		source: data.source.kind,
		repo: typeof data.source.repo === "string" ? data.source.repo : "",
		version: typeof data.version_number === "number" ? data.version_number : 1,
		base: {
			ref: typeof base.ref === "string" ? base.ref : "",
			sha: typeof base.sha === "string" ? base.sha : null,
		},
		stats: {
			files: count(data.stats.files),
			additions: count(data.stats.additions),
			deletions: count(data.stats.deletions),
			collapsed: count(data.stats.collapsed),
		},
		files,
	};
}

/** Where the card leads: the panel beside its thread, or the full page on a phone (and where the thread's path is not known). */
export function toDiffOpenHref(
	card: Pick<DiffCardData, "id">,
	where: { readonly threadId: string; readonly threadPath: string; readonly narrow: boolean },
): string {
	return where.narrow || where.threadPath === ""
		? paths.diff(where.threadId, card.id)
		: withPanel(where.threadPath, panelValue.diff(card.id));
}

const sourceText = {
	pr: "diffs.source.pr",
	commit: "diffs.source.commit",
	worktree: "diffs.source.worktree",
	range: "diffs.source.range",
	proposal: "diffs.source.proposal",
} as const;

/** The `diff@1` card as the thread shows it: the heading, the first files, what is more and the one-line summary. */
export function toDiffCardViewModel(card: DiffCardData, href: string): DiffCardViewModel {
	const hidden = Math.max(card.stats.files - card.files.length, 0);
	const collapsed = card.stats.collapsed;
	const base = card.base.sha ? `${card.base.ref}@${card.base.sha.slice(0, 7)}` : card.base.ref;
	return {
		id: card.id,
		heading: translate("diffCard.heading", {
			source: translate(sourceText[card.source]),
			repo: card.repo,
		}),
		version: translate("diffs.version", { number: String(card.version) }),
		rows: card.files.map((file) => ({
			key: file.path,
			status: toStatus(file.status),
			path: file.path,
			counts: file.collapsed
				? translate("diffCard.collapsed")
				: `${signed("+", file.additions)} ${signed("−", file.deletions)}`,
		})),
		more:
			hidden > 0 || collapsed > 0
				? translate("diffCard.more", { count: String(hidden), collapsed: String(collapsed) })
				: "",
		summary: translate("diffCard.summary", {
			files: String(card.stats.files),
			additions: String(card.stats.additions),
			deletions: String(card.stats.deletions),
			base,
		}),
		openHref: href,
		openLabel: translate("diffCard.open"),
	};
}
