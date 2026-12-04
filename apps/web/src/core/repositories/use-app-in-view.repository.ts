import { useSelector } from "react-redux";
import { selectAppInView } from "../store/app-view.slice";

/** Whether the person is looking at the app: the tab is visible and the window has focus. */
export function useAppInViewRepository(): boolean {
	return useSelector(selectAppInView);
}
