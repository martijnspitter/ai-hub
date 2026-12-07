import type { CommandViewData } from "@/core/actions/command-view";
import { toSubAgentsToStopViewData } from "../services/work.mapper";
import { useWorkForStopView } from "./use-work-for-stop-view.use-case";

/** The items of the `work.subAgentsToStop` view: the sub-agents of your swarms at work. */
export function useSubAgentsToStopCommandView(): CommandViewData {
	const { status, state } = useWorkForStopView();
	return toSubAgentsToStopViewData(status, state, Date.now());
}
