import { useSelector } from "react-redux";
import { selectVisualizationViewer } from "../store/visualization.slice";

/** Whether the viewer is open and the diagram or chart it shows (or showed last). */
export function useVisualizationViewerRepository() {
	return useSelector(selectVisualizationViewer);
}
