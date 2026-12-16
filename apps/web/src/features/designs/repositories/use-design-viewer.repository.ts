import { useSelector } from "react-redux";
import { type DesignViewersRootState, selectDesignViewer } from "../store/design-viewers.slice";
import type { DesignViewerState } from "../types/design.types";

/** What is chosen in the full-size view of a view scope: its width preset and whether it compares. */
export function useDesignViewerRepository(scope: string): DesignViewerState {
	return useSelector((state: DesignViewersRootState) => selectDesignViewer(state, scope));
}
