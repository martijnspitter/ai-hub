import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { PlacementChoice, RunnerPlacement } from "../types/placements.types";

export interface IPlacementsAdapter {
	/** Where a runner of yours works in each org repo (`list_runner_repo_placements`), all pages. */
	listPlacements(runnerId: string): Promise<RunnerPlacement[]>;
	/** Chooses where a runner works in a repo (`set_runner_repo_placement`, person-only); it arrives as `runner.repo_placement_set`. */
	setPlacement(choice: PlacementChoice, key: string): Promise<void>;
}

export const PlacementsAdapterToken = createToken<IPlacementsAdapter>("PlacementsAdapter");

const PAGE_SIZE = 200;

export function createPlacementsAdapter(client: HubApiClient): IPlacementsAdapter {
	return {
		async listPlacements(runnerId) {
			const out: RunnerPlacement[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/runners/{runner_id}/repo-placements", {
						params: {
							path: { runner_id: runnerId },
							query: after ? { limit: PAGE_SIZE, after } : { limit: PAGE_SIZE },
						},
					}),
				);
				out.push(
					...page.data.map((p) => ({
						repoId: p.repo_id,
						mode: p.mode,
						folder: p.folder,
						check: p.check,
						checkedAt: p.checked_at,
					})),
				);
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
		async setPlacement(choice, key) {
			await unwrap(
				client.POST("/runners/{runner_id}/repo-placements/{repo_id}", {
					params: {
						path: { runner_id: choice.runnerId, repo_id: choice.repoId },
						header: { "Idempotency-Key": key },
					},
					body:
						choice.mode === "folder"
							? { mode: "folder", folder: choice.folder }
							: { mode: "automatic" },
				}),
			);
		},
	};
}
