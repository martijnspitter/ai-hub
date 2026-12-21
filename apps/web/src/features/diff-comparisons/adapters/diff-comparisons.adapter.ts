import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";

/**
 * What the diff comparisons feature asks of the hub (#849, `get_diff_comparison`): the change between two versions of a
 * diff, which the hub asks the source for (a pull request's two pushes, through the GitHub connection) and keeps once per
 * pair. The comparison is a diff artifact; the diff view reads it (`get_artifact`, `get_artifact_content`) like any other.
 */
export interface IDiffComparisonsAdapter {
	/** The comparison of `from` (earlier) with `to` (later): resolves to its artifact's id; a refusal is a `HubApiProblem`. */
	getComparison(to: string, from: string, key: string): Promise<string>;
}

export const DiffComparisonsAdapterToken =
	createToken<IDiffComparisonsAdapter>("DiffComparisonsAdapter");

export function createDiffComparisonsAdapter(client: HubApiClient): IDiffComparisonsAdapter {
	return {
		async getComparison(to, from, key) {
			const detail = await unwrap(
				client.POST("/artifacts/{artifact_id}/comparison", {
					params: { path: { artifact_id: to }, header: { "Idempotency-Key": key } },
					body: { from },
				}),
			);
			return detail.artifact.id;
		},
	};
}
