// The model of comparing two versions of a diff (#849, docs/design/diff-view.md §4): what is asked of the hub, what the
// view keeps while it asks, and the view models of the picker, the comparison's header and the problems the hub can give.

import type { DiffBannerViewModel } from "@/features/diff-code";

/** Where a diff is drawn: beside its thread or full width (the diffs feature's `DiffSurface`). */
type Surface = "panel" | "page";

/** What `get_diff_comparison` needs: the later version (`to`), the earlier (`from`), and where the answer opens. */
export interface GetDiffComparisonPayload {
	readonly threadId: string;
	/** The thread's own path, where the panel opens; empty when unknown. */
	readonly threadPath: string;
	readonly to: string;
	readonly from: string;
	readonly surface: Surface;
	/** `?mode=` as the URL has it, kept so an explicit choice survives the move. */
	readonly mode: "unified" | "split" | undefined;
}

/** Why the hub refused a comparison: its problem, kept to say in place. */
export interface ComparisonFailure {
	readonly from: string;
	readonly code: string;
	readonly title: string;
	readonly hint: string | null;
}

/** What one diff on screen keeps about comparing: whether the picker is open, and what the hub refused last. */
export interface DiffComparisonState {
	readonly open: boolean;
	readonly failure: ComparisonFailure | null;
}

export const initialDiffComparison: DiffComparisonState = { open: false, failure: null };

export type DiffComparisonChange =
	| { readonly kind: "open"; readonly open: boolean }
	| { readonly kind: "failed"; readonly failure: ComparisonFailure }
	/** A new attempt starts: the picker closes and the last refusal goes. */
	| { readonly kind: "attempt" }
	/** The view went away. */
	| { readonly kind: "reset" };

/** The `change_diff_comparison` payload: one change to one diff's comparing state. */
export interface DiffComparisonChangePayload {
	readonly diffId: string;
	readonly change: DiffComparisonChange;
}

// --- View models ---------------------------------------------------------------------------------------------------

/** One earlier version the picker offers. */
export interface ComparisonOptionViewModel {
	readonly id: string;
	/** "v1", "v1 · no commit", "v1 · showing". */
	readonly label: string;
	/** A version with no commit can't be compared (a worktree diff). */
	readonly disabled: boolean;
}

export interface ComparisonPickerViewModel {
	/** "Compare with", or "Compare with v1" while a comparison is open. */
	readonly label: string;
	readonly options: readonly ComparisonOptionViewModel[];
	readonly open: boolean;
	/** The hub is asked (the first compare of a pull request reads GitHub). */
	readonly pending: boolean;
	/** A phone: the picker is a sheet from the bottom. */
	readonly sheet: boolean;
}

/** What an open comparison says about itself. */
export interface ComparisonHeaderViewModel {
	/** "Changes since v1". */
	readonly title: string;
	/** "Comments stay on their versions: open v2 to read or write them." */
	readonly note: string;
	/** "Show v2 in full". */
	readonly backLabel: string;
	readonly backHref: string;
}

/** What the version switcher shows while a comparison is open: the chain of the later version, not the comparison's own. */
export interface ComparisonChainViewModel {
	/** "v1 → v2". */
	readonly versionLabel: string;
	readonly versions: readonly {
		readonly id: string;
		readonly label: string;
		readonly href: string;
		readonly current: boolean;
	}[];
	/** A push after the later version: a link, the comparison stays until the person picks again. */
	readonly newer: DiffBannerViewModel | null;
}

/** A refusal of the hub, in place. */
export interface ComparisonProblemViewModel {
	readonly title: string;
	/** The hub's hint, as it gave it. */
	readonly hint: string;
	/** `hub diff post --range a..b`: the command the hint hands over, to copy. */
	readonly command: string | null;
	/** What to do about it besides reading: open Settings → Connections, or ask again. */
	readonly remedy: "connections" | "retry" | null;
	/** The earlier version it was asked for. */
	readonly from: string;
}

export interface DiffComparisonViewModel {
	/** Null where there is nothing to compare with: the first version, or a diff that is not in a chain. */
	readonly picker: ComparisonPickerViewModel | null;
	/** Set while the diff on screen is a comparison. */
	readonly header: ComparisonHeaderViewModel | null;
	readonly chain: ComparisonChainViewModel | null;
	readonly problem: ComparisonProblemViewModel | null;
}

export const noComparison: DiffComparisonViewModel = {
	picker: null,
	header: null,
	chain: null,
	problem: null,
};

/** What the view's controls call. */
export interface DiffComparisonHandlers {
	readonly onOpenPicker: (open: boolean) => void;
	/** Compare with the earlier version `from`. */
	readonly onCompare: (from: string) => void;
	readonly onOpenConnections: () => void;
	readonly onCopyCommand: (command: string) => Promise<boolean>;
}
