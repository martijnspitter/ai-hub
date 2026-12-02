import { useSelector } from "react-redux";
import {
	type AskConfirmationsRootState,
	selectAskConfirmation,
} from "../store/ask-confirmations.slice";
import type { AskConfirmation } from "../types/inbox.types";

/** The answer waiting for its confirmation in this view scope; null when none is. */
export function useAskConfirmationRepository(scope: string): AskConfirmation | null {
	return useSelector((state: AskConfirmationsRootState) => selectAskConfirmation(state, scope));
}
