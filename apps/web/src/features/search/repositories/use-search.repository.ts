import { useSelector } from "react-redux";
import {
	type SearchRootState,
	selectSearchDraft,
	selectSearchResults,
} from "../store/search.slice";

/** What a view scope read of a search; null before the first answer. */
export function useSearchResultsRepository(scope: string) {
	return useSelector((state: SearchRootState) => selectSearchResults(state, scope));
}

/** The text typed into the page's search box, over the query it was typed for. */
export function useSearchDraftRepository(scope: string) {
	return useSelector((state: SearchRootState) => selectSearchDraft(state, scope));
}
