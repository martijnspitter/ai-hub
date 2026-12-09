import { useSelector } from "react-redux";
import type { AskContextsRootState } from "../store/ask-contexts.slice";

/** The asks whose context is open, by ask id (#621); an ask without an entry is folded. */
export function useAskContextsRepository(): Readonly<Record<string, true>> {
	return useSelector((state: AskContextsRootState) => state.askContexts);
}
