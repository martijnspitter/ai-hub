import { isTranslationKey, translate } from "@/core/i18n/translate";
import type { Artifact } from "@/features/designs";
import { toNewerVersionBanner } from "@/features/diff-code";
import type {
	ComparisonChainViewModel,
	ComparisonFailure,
	ComparisonHeaderViewModel,
	ComparisonOptionViewModel,
	ComparisonPickerViewModel,
	ComparisonProblemViewModel,
	DiffComparisonState,
	DiffComparisonViewModel,
} from "../types/diff-comparison.types";
import { noComparison } from "../types/diff-comparison.types";

/** What the mapper reads: the diff on screen, the artifacts known (every version of its chain), and what is going on. */
export interface DiffComparisonInput {
	readonly artifact: Artifact | undefined;
	readonly artifacts: Readonly<Record<string, Artifact>>;
	readonly state: DiffComparisonState;
	/** The hub is being asked. */
	readonly pending: boolean;
	/** A phone. */
	readonly narrow: boolean;
	/** Where a version of the chain opens, in the same view. */
	readonly hrefOf: (id: string) => string;
}

const labelOf = (chain: readonly string[], id: string): string | null => {
	const at = chain.indexOf(id);
	return at < 0 ? null : translate("diffComparisons.version", { number: String(at + 1) });
};

/** The command a hint hands over (`hub diff post --range a..b`), between backticks; null when it names none. */
export function commandIn(hint: string): string | null {
	return /`([^`]+)`/.exec(hint)?.[1] ?? null;
}

function toProblem(failure: ComparisonFailure | null): ComparisonProblemViewModel | null {
	if (!failure) {
		return null;
	}
	const key = `problem.${failure.code}`;
	const hint = failure.hint ?? "";
	return {
		title: isTranslationKey(key) ? translate(key) : failure.title,
		hint,
		command: failure.code === "comparison_not_available" ? commandIn(hint) : null,
		remedy:
			failure.code === "github_not_connected"
				? "connections"
				: failure.code === "github_unavailable"
					? "retry"
					: null,
		from: failure.from,
	};
}

/** The earlier versions of `later` the picker offers: one with no commit (a worktree diff) is there but disabled. */
function toOptions(
	input: DiffComparisonInput,
	chain: readonly string[],
	laterId: string,
	shownFrom: string | undefined,
): readonly ComparisonOptionViewModel[] {
	const laterHasCommit = Boolean(input.artifacts[laterId]?.revision);
	return chain.slice(0, chain.indexOf(laterId)).map((id) => {
		const hasCommit = Boolean(input.artifacts[id]?.revision);
		const reason = !laterHasCommit
			? translate("diffComparisons.laterNoCommit", { version: labelOf(chain, laterId) ?? "" })
			: !hasCommit
				? translate("diffComparisons.noCommit")
				: id === shownFrom
					? translate("diffComparisons.showing")
					: "";
		return {
			id,
			label: [labelOf(chain, id), reason].filter(Boolean).join(" · "),
			disabled: !laterHasCommit || !hasCommit,
		};
	});
}

function toPicker(
	input: DiffComparisonInput,
	chain: readonly string[],
	laterId: string,
	shownFrom: string | undefined,
): ComparisonPickerViewModel | null {
	const options = toOptions(input, chain, laterId, shownFrom);
	const shown = shownFrom ? labelOf(chain, shownFrom) : null;
	return options.length === 0
		? null
		: {
				label: shown
					? translate("diffComparisons.compareWithVersion", { version: shown })
					: translate("diffComparisons.compareWith"),
				options,
				open: input.state.open,
				pending: input.pending,
				sheet: input.narrow,
			};
}

function toHeader(
	chain: readonly string[],
	laterId: string,
	fromId: string,
	hrefOf: (id: string) => string,
): ComparisonHeaderViewModel {
	const from = labelOf(chain, fromId);
	const later = labelOf(chain, laterId);
	return {
		title: from
			? translate("diffComparisons.title", { version: from })
			: translate("diffComparisons.titleUnknown"),
		note: later
			? translate("diffComparisons.note", { version: later })
			: translate("diffComparisons.noteUnknown"),
		backLabel: later
			? translate("diffComparisons.back", { version: later })
			: translate("diffComparisons.backUnknown"),
		backHref: hrefOf(laterId),
	};
}

function toChain(
	chain: readonly string[],
	laterId: string,
	fromId: string,
	hrefOf: (id: string) => string,
): ComparisonChainViewModel {
	const from = labelOf(chain, fromId);
	const later = labelOf(chain, laterId);
	return {
		versionLabel:
			from && later
				? translate("diffComparisons.range", { from, to: later })
				: translate("diffComparisons.changes"),
		versions: chain.map((id) => ({
			id,
			label: labelOf(chain, id) ?? "",
			href: hrefOf(id),
			current: false,
		})),
		newer: toNewerVersionBanner(chain, laterId, hrefOf),
	};
}

/**
 * Comparing a diff with an earlier version (#849): the picker of the versions before the one on screen (a version with
 * no commit is disabled), what a comparison says about itself while it is open (it is a diff of its own; the version
 * switcher shows the chain of the later version and a push after it is offered, never opened for the person), and the
 * hub's last refusal in place. A diff not in a chain, or the first version, has nothing to compare with.
 */
export function toDiffComparisonViewModel(input: DiffComparisonInput): DiffComparisonViewModel {
	const { artifact } = input;
	if (artifact?.kind !== "diff") {
		return noComparison;
	}
	const compare = artifact.compare;
	const laterId = compare?.to ?? artifact.id;
	const chain = input.artifacts[laterId]?.versions ?? (compare ? [] : artifact.versions);
	return {
		picker: toPicker(input, chain, laterId, compare?.from),
		header: compare ? toHeader(chain, laterId, compare.from, input.hrefOf) : null,
		chain: compare ? toChain(chain, laterId, compare.from, input.hrefOf) : null,
		problem: toProblem(input.state.failure),
	};
}
