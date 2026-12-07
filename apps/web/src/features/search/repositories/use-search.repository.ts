import { useSelector } from "react-redux";
import {
	type SearchRootState,
	selectSearchContext,
	selectSearchResults,
} from "../store/search.slice";

/** What a view scope read of a search; null before the first answer. */
export function useSearchResultsRepository(scope: string) {
	return useSelector((state: SearchRootState) => selectSearchResults(state, scope));
}

/** What a view scope read around the hit the detail pane shows; null before the answer. */
export function useSearchContextRepository(scope: string) {
	return useSelector((state: SearchRootState) => selectSearchContext(state, scope));
}
