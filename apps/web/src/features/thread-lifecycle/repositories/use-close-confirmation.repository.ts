import { useSelector } from "react-redux";
import {
	type CloseConfirmationsRootState,
	selectCloseConfirmation,
	selectLatestCloseConfirmation,
	selectUnshownCommandCentreConfirmation,
} from "../store/close-confirmations.slice";
import type { CloseConfirmation } from "../types/thread-lifecycle.types";

/** The close or archive of this thread that waits for its confirmation; null when none does. */
export function useCloseConfirmationRepository(threadId: string): CloseConfirmation | null {
	return useSelector((state: CloseConfirmationsRootState) =>
		selectCloseConfirmation(state, threadId),
	);
}

/** The one the command centre shows: the thread asked about last. */
export function useLatestCloseConfirmationRepository(): CloseConfirmation | null {
	return useSelector(selectLatestCloseConfirmation);
}

/** A confirmation asked in the command centre that it has not shown yet. */
export function useUnshownCloseConfirmationRepository(): CloseConfirmation | null {
	return useSelector(selectUnshownCommandCentreConfirmation);
}
