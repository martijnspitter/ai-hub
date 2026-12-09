import { useSelector } from "react-redux";
import {
	type PlacementsRootState,
	selectPlacementDrafts,
	selectPlacementsByRunner,
} from "../store/placements.slice";

/** Where each of your runners works in each repo, by runner id; a runner is absent until read. */
export function useRunnerPlacementsRepository() {
	return useSelector(selectPlacementsByRunner);
}

/** The unsaved changes of this view's rows, by row key. */
export function usePlacementDraftsRepository(scope: string) {
	return useSelector((state: PlacementsRootState) => selectPlacementDrafts(state, scope));
}
