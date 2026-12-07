import { useSelector } from "react-redux";
import { selectKnownRepos } from "../store/repos.slice";

/** The repos last read; null until read. */
export function useKnownReposRepository(): readonly string[] | null {
	return useSelector(selectKnownRepos);
}
