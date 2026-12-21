import { panelValue, withDiffSearch, withPanel } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";
import type { GetDiffComparisonPayload } from "../types/diff-comparison.types";

/**
 * Where a comparison opens once `get_diff_comparison` answered: the same place the version it was asked from is drawn,
 * the panel beside its thread or the page (the panel's thread path is unknown on the page, so it opens there too).
 */
export function comparisonHref(
	where: Pick<GetDiffComparisonPayload, "threadId" | "threadPath" | "surface" | "mode">,
	comparisonId: string,
): string {
	const place =
		where.surface === "panel" && where.threadPath !== ""
			? withPanel(where.threadPath, panelValue.diff(comparisonId))
			: paths.diff(where.threadId, comparisonId);
	return where.mode ? withDiffSearch(place, { mode: where.mode }) : place;
}
