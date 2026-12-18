import { type HubApiClient, HubApiProblem, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { DiffDocument } from "@/features/diff-code";
import { toDiffDocument } from "@/features/diff-code";

/**
 * What the diffs feature asks of the hub for a diff's content (ADR-0036, ADR-0039): `get_artifact_content`, JSON of
 * `application/vnd.ai-hub.diff+json` (`DiffContentV1`). Its metadata and version chain are `get_artifact`, which the
 * designs feature reads (an artifact is an artifact, whatever its kind).
 */
export interface IDiffsAdapter {
	/** A diff's content; rejects with a `HubApiProblem` when the hub refuses (`artifact_withdrawn`…) or it isn't a diff. */
	getContent(id: string): Promise<DiffDocument>;
}

export const DiffsAdapterToken = createToken<IDiffsAdapter>("DiffsAdapter");

const notADiff = new HubApiProblem({
	type: "about:blank",
	title: "Not a diff",
	status: 422,
	code: "artifact_not_a_diff",
	hint: "Open a diff from the message that carries it.",
});

function parse(text: string): unknown {
	try {
		return JSON.parse(text);
	} catch {
		return null;
	}
}

export function createDiffsAdapter(client: HubApiClient): IDiffsAdapter {
	return {
		async getContent(id) {
			// As text: a design's HTML is no JSON, and what isn't a diff is told so instead of failing in the parser.
			const text = await unwrap(
				client.GET("/artifacts/{artifact_id}/content", {
					params: { path: { artifact_id: id } },
					parseAs: "text",
				}),
			);
			const document = toDiffDocument(parse(text));
			if (!document) {
				throw notADiff;
			}
			return document;
		},
	};
}
