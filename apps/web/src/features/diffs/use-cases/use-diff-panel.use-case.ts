import { parsePanel } from "@/shared/lib/panel";
import { useDiffsAvailableRepository } from "../repositories/use-diffs-available.repository";

/** Which diff `?panel=` names for the panel beside a thread (#443); empty for another panel or where diffs aren't offered. */
export function useDiffPanel(panel: string) {
	const available = useDiffsAvailableRepository();
	const parsed = parsePanel(panel);
	return { viewModel: { diffId: available && parsed?.kind === "diff" ? parsed.diffId : "" } };
}
