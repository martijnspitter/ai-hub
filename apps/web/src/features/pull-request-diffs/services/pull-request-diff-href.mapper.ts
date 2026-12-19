import { panelValue, withPanel } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";

/**
 * Where a diff opens once `get_pull_request_diff` answered: the panel beside its thread, or the page on a phone and
 * where the thread's path is not known (the same rule as the `diff@1` card's "Open diff").
 */
export function pullRequestDiffHref(
	where: { readonly threadId: string; readonly threadPath: string; readonly narrow: boolean },
	diffId: string,
): string {
	return where.narrow || where.threadPath === ""
		? paths.diff(where.threadId, diffId)
		: withPanel(where.threadPath, panelValue.diff(diffId));
}
