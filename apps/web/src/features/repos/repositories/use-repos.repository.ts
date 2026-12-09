import { useSelector } from "react-redux";
import {
	type ReposRootState,
	selectKnownRepos,
	selectOrgRepos,
	selectRepoDraft,
	selectRepoPeople,
	selectRepoRemoval,
	selectRepoSuggestions,
	selectSuggestionsStale,
} from "../store/repos.slice";

/** The remotes on the org's list, for the pickers; null until read. */
export function useKnownReposRepository(): readonly string[] | null {
	return useSelector(selectKnownRepos);
}

/** The org's repos, oldest first; null until read. */
export function useOrgReposRepository() {
	return useSelector(selectOrgRepos);
}

/** What runners report and the list doesn't have; null until read. */
export function useRepoSuggestionsRepository() {
	return useSelector(selectRepoSuggestions);
}

/** How many repos were removed since the page opened (the suggestions may have changed). */
export function useSuggestionsStaleRepository(): number {
	return useSelector(selectSuggestionsStale);
}

/** Names of the people who added repos, by user id. */
export function useRepoPeopleRepository() {
	return useSelector(selectRepoPeople);
}

/** What was typed into the Add form of this view. */
export function useRepoDraftRepository(scope: string) {
	return useSelector((state: ReposRootState) => selectRepoDraft(state, scope));
}

/** The removal this view asks to confirm, or null. */
export function useRepoRemovalRepository(scope: string) {
	return useSelector((state: ReposRootState) => selectRepoRemoval(state, scope));
}
