import { useSelector } from "react-redux";
import { type SelectionRootState, selectSelectedId } from "../store/selection.slice";

/** The selected item of the list a view scope owns (null: nothing selected). */
export function useSelectionRepository(scope: string): string | null {
	return useSelector((state: SelectionRootState) => selectSelectedId(state, scope));
}
