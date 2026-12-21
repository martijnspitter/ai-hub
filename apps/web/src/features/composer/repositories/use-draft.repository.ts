import { useSelector } from "react-redux";
import { type DraftsRootState, selectDraft } from "../store/drafts.slice";
import type { Draft } from "../types/composer.types";

/** What is typed into the composer of this view scope. */
export function useDraftRepository(scope: string): Draft {
	return useSelector((state: DraftsRootState) => selectDraft(state, scope));
}
