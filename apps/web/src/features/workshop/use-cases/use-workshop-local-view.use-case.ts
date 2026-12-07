import type { CommandViewData } from "@/core/actions/command-view";
import { toLocalDemoData } from "../services/workshop-demo.mapper";

/** The workshop's command view with local items: everything it has; the command centre filters it as the person types. */
export function useWorkshopLocalView(): CommandViewData {
	return toLocalDemoData();
}
