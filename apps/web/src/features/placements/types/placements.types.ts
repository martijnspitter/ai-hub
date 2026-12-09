import type { components } from "@/shared/api/schema.gen";

/** The key of one row: a runner and an org repo. */
export const placementKey = (runnerId: string, repoId: string) => `${runnerId}/${repoId}`;

/** `automatic` (a managed clone, or the runner's own folders) or `folder` (one the owner chose). */
type PlacementMode = components["schemas"]["RepoPlacementMode"];

/** What the daemon found at the folder (`environment`: its own environment names the repo and wins). Clients tolerate other values. */
type PlacementCheck = components["schemas"]["RepoPlacementCheck"];

/**
 * Where one of your runners works in one org repo (`list_runner_repo_placements`, `runner.repo_placement_*` events).
 * `folder` is a local path of your own machine: only you receive it (ADR-0002 amendment 1).
 */
export interface RunnerPlacement {
	readonly repoId: string;
	readonly mode: PlacementMode;
	readonly folder: string | null;
	/** The daemon's last report; null until it reports. */
	readonly check: PlacementCheck | null;
	readonly checkedAt: string | null;
}

/** What is typed into one row's controls and not saved yet. */
export interface PlacementDraft {
	readonly mode: PlacementMode;
	readonly folder: string;
}

/** What Save sends. */
export interface PlacementChoice {
	readonly runnerId: string;
	readonly repoId: string;
	readonly mode: PlacementMode;
	readonly folder: string;
}

type Tone = "neutral" | "accent" | "success" | "warning" | "danger";

/** The daemon's report next to a folder, worded for people. */
export interface PlacementCheckViewModel {
	/** `pending` until the daemon has checked. */
	readonly state: "pending" | "ok" | "problem" | "environment";
	readonly tone: Tone;
	readonly text: string;
}

/** One org repo on one runner: Automatic or This folder. */
export interface PlacementRowViewModel {
	readonly key: string;
	readonly runnerId: string;
	readonly repoId: string;
	/** `acme/web-app`; the whole remote on two hosts that share it. */
	readonly label: string;
	readonly remote: string;
	/** Whether this runner has the repo checked out, or will clone it, or can't work in it yet. */
	readonly checkout: { readonly text: string; readonly tone: Tone };
	/** The daemon's environment names this repo here and wins: nothing to choose. */
	readonly readOnly: boolean;
	readonly mode: PlacementMode;
	/** A folder is what the hub has saved (not just typed). */
	readonly savedFolder: boolean;
	readonly folder: string;
	/** The check of the folder that is saved; null for Automatic and while the field has an unsaved change. */
	readonly check: PlacementCheckViewModel | null;
	readonly canSave: boolean;
	/** The context data of `settings.runner.placement` for the Save button. */
	readonly saveData: Readonly<Record<string, string>>;
}

/** One runner of yours with its repos. */
export interface PlacementRunnerViewModel {
	readonly id: string;
	readonly name: string;
	readonly presence: string;
	readonly tone: Tone;
	/** "Managed clones use 460 MB on this computer." */
	readonly disk: string;
	readonly placementsStatus: "loading" | "failed" | "ready";
	readonly rows: readonly PlacementRowViewModel[];
}
