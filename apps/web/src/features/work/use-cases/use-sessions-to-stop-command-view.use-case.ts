import type { CommandViewData } from "@/core/actions/command-view";
import { toSessionsToStopViewData } from "../services/work.mapper";
import { useWorkForStopView } from "./use-work-for-stop-view.use-case";

/** The items of the `work.sessionsToStop` view: your agent's open sessions. */
export function useSessionsToStopCommandView(): CommandViewData {
	const { status, state } = useWorkForStopView();
	return toSessionsToStopViewData(status, state, Date.now());
}
