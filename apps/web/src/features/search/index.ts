// Public surface of the search feature (#314, #403): search is a view of the command centre (registered through
// `searchCommandView`), and the command centre's own list shows the hub's message hits under its items (a read it
// starts by view scope, and the one-line hits).
export { searchActions } from "./actions/search.action";
export { useSearchResultsRepository } from "./repositories/use-search.repository";
export { registerSearchFeature, searchCommandView } from "./search.feature";
export { toSearchPreviews, toSearchState } from "./services/search.mapper";
export { SearchServiceToken } from "./services/search.service";
export { type SearchRootState, searchReducer } from "./store/search.slice";
export type { SearchPreview } from "./types/search.types";
