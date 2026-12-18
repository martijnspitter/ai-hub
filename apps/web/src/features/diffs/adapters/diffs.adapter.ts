import { createToken } from "@/core/di/container";
import type { DiffRecord } from "../types/diff.types";

/**
 * What the diffs feature asks of the hub (ADR-0036, ADR-0039): a diff artifact's metadata with its version chain
 * (`get_artifact`) and its content (`get_artifact_content`, JSON), as one read. The hub's API for kind `diff` is not
 * wired yet: until it is, the stand-in answers (`in-memory-diffs.adapter.ts`). Wiring replaces the stand-in with an
 * adapter that reads those two operations and maps the content with `toDiffDocument`.
 */
export interface IDiffsAdapter {
	/** A diff with its version chain; rejects with a `HubApiProblem` (`artifact_not_found`…) when the hub refuses. */
	get(id: string): Promise<DiffRecord>;
}

export const DiffsAdapterToken = createToken<IDiffsAdapter>("DiffsAdapter");
