import { useSelector } from "react-redux";
import type { AskNotesRootState } from "../store/ask-notes.slice";
import type { AskNoteDraft } from "../types/inbox.types";

/** The notes being written for asks, by ask id; an ask without an entry has none open. */
export function useAskNotesRepository(): Readonly<Record<string, AskNoteDraft>> {
	return useSelector((state: AskNotesRootState) => state.askNotes);
}
