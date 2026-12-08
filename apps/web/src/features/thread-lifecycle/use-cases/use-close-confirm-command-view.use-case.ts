import type { CommandViewData } from "@/core/actions/command-view";
import { useLatestCloseConfirmationRepository } from "../repositories/use-close-confirmation.repository";
import { toCloseConfirmViewData } from "../services/close-confirmation.mapper";

/** The items of the command centre's `thread.closeConfirm` view (#584): the confirmation of the thread asked about last. */
export function useCloseConfirmCommandView(): CommandViewData {
	return toCloseConfirmViewData(useLatestCloseConfirmationRepository());
}
