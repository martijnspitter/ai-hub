import { useSelector } from "react-redux";
import { selectAskAnswerNotes } from "../store/ask-answer-notes.slice";

/** The note each answered ask came with (#734), by ask id; an ask answered without one has no entry. */
export function useAskAnswerNotesRepository(): Readonly<Record<string, string>> {
	return useSelector(selectAskAnswerNotes);
}
