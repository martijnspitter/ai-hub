import { translate } from "@/core/i18n/translate";
import type { Runner } from "@/features/agent";
import type { OrgRepo } from "@/features/repos";
import { formatBytes } from "@/shared/lib/bytes";
import { shortRepo } from "@/shared/lib/repos";
import {
	type PlacementCheckViewModel,
	type PlacementDraft,
	type PlacementRowViewModel,
	type PlacementRunnerViewModel,
	placementKey,
	type RunnerPlacement,
} from "../types/placements.types";

const presenceTones = { working: "accent", idle: "success", offline: "neutral" } as const;

const automatic = (repoId: string): RunnerPlacement => ({
	repoId,
	mode: "automatic",
	folder: null,
	check: null,
	checkedAt: null,
});

/** What the daemon found at a saved folder, in words a person uses; `offline` changes only what "not yet" says. */
function toCheckViewModel(
	check: RunnerPlacement["check"],
	offline: boolean,
): PlacementCheckViewModel {
	switch (check) {
		case null:
			return {
				state: "pending",
				tone: "neutral",
				text: translate(offline ? "placements.check.pendingOffline" : "placements.check.pending"),
			};
		case "ok":
			return { state: "ok", tone: "success", text: translate("placements.check.ok") };
		case "not_found":
			return { state: "problem", tone: "danger", text: translate("placements.check.notFound") };
		case "not_a_repo":
			return { state: "problem", tone: "danger", text: translate("placements.check.notARepo") };
		case "different_remote":
			return {
				state: "problem",
				tone: "danger",
				text: translate("placements.check.differentRemote"),
			};
		case "environment":
			return {
				state: "environment",
				tone: "neutral",
				text: translate("placements.check.environment"),
			};
		default:
			// A check a newer hub invented: say so rather than guess.
			return { state: "problem", tone: "warning", text: translate("placements.check.unknown") };
	}
}

function checkoutOf(runner: Runner, remote: string): PlacementRowViewModel["checkout"] {
	if (runner.repos.includes(remote)) {
		return { text: translate("placements.checkout.has"), tone: "success" };
	}
	if (runner.canServe.includes(remote)) {
		return { text: translate("placements.checkout.willClone"), tone: "neutral" };
	}
	return { text: translate("placements.checkout.cannot"), tone: "warning" };
}

function toRow(
	runner: Runner,
	repo: OrgRepo,
	label: string,
	saved: RunnerPlacement,
	draft: PlacementDraft | undefined,
): PlacementRowViewModel {
	const key = placementKey(runner.id, repo.id);
	const readOnly = saved.check === "environment";
	const mode = readOnly ? saved.mode : (draft?.mode ?? saved.mode);
	const folder = draft?.folder ?? saved.folder ?? "";
	const typed = folder.trim();
	const savedFolder = saved.mode === "folder" ? saved.folder : null;
	const changed = draft !== undefined && typed !== (savedFolder ?? "");
	const canSave = !readOnly && mode === "folder" && typed !== "" && typed !== (savedFolder ?? "");
	const showCheck = readOnly || (saved.mode === "folder" && mode === "folder" && !changed);
	return {
		key,
		runnerId: runner.id,
		repoId: repo.id,
		label,
		remote: repo.remote,
		checkout: checkoutOf(runner, repo.remote),
		readOnly,
		mode,
		savedFolder: savedFolder !== null,
		folder,
		check: showCheck ? toCheckViewModel(saved.check, runner.presence === "offline") : null,
		canSave,
		saveData: { runnerId: runner.id, repoId: repo.id, mode: "folder", folder: typed },
	};
}

/** The short form of each repo, or the whole remote where two hosts share it. */
function labelsOf(repos: readonly OrgRepo[]): Map<string, string> {
	const counts = new Map<string, number>();
	for (const repo of repos) {
		counts.set(shortRepo(repo.remote), (counts.get(shortRepo(repo.remote)) ?? 0) + 1);
	}
	return new Map(
		repos.map((repo) => [
			repo.id,
			(counts.get(shortRepo(repo.remote)) ?? 0) > 1 ? repo.remote : shortRepo(repo.remote),
		]),
	);
}

/** One section per runner, by name, each with a row per org repo (oldest first, as the hub lists them). */
export function toRunnerSections(
	runners: readonly Runner[],
	repos: readonly OrgRepo[],
	byRunner: Readonly<Record<string, Readonly<Record<string, RunnerPlacement>>>>,
	drafts: Readonly<Record<string, PlacementDraft>> | undefined,
	placementsFailed: boolean,
): PlacementRunnerViewModel[] {
	const labels = labelsOf(repos);
	return runners
		.toSorted((a, b) => a.name.localeCompare(b.name) || a.id.localeCompare(b.id))
		.map((runner) => {
			const placements = byRunner[runner.id];
			return {
				id: runner.id,
				name: runner.name,
				presence: translate(`placements.presence.${runner.presence}`),
				tone: presenceTones[runner.presence],
				disk:
					runner.managedClonesBytes > 0
						? translate("placements.disk.used", { size: formatBytes(runner.managedClonesBytes) })
						: translate("placements.disk.none"),
				placementsStatus: placements ? ("ready" as const) : placementsFailed ? "failed" : "loading",
				rows: placements
					? repos.map((repo) =>
							toRow(
								runner,
								repo,
								labels.get(repo.id) ?? repo.remote,
								placements[repo.id] ?? automatic(repo.id),
								drafts?.[placementKey(runner.id, repo.id)],
							),
						)
					: [],
			};
		});
}
