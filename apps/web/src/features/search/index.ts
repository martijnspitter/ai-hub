// Public surface of the search feature (#314): the search page at `/search`, and what the command centre needs to show
// message results under its own items (a read it starts by view scope, and the one-line hits).
export { searchActions } from "./actions/search.action";
export { useSearchResultsRepository } from "./repositories/use-search.repository";
export { registerSearchFeature } from "./search.feature";
export { toSearchPreviews, toSearchState } from "./services/search.mapper";
export { SearchServiceToken } from "./services/search.service";
export { type SearchRootState, searchReducer } from "./store/search.slice";
export type { SearchPreview } from "./types/search.types";
export { SearchView } from "./views/search.view";
