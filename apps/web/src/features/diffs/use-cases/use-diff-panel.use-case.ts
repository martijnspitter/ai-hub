import { parsePanel } from "@/shared/lib/panel";

/** Which diff `?panel=` names for the panel beside a thread (#443); empty for another panel. */
export function useDiffPanel(panel: string) {
	const parsed = parsePanel(panel);
	return { viewModel: { diffId: parsed?.kind === "diff" ? parsed.diffId : "" } };
}
