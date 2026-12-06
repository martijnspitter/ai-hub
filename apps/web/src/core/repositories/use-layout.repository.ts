import { useSelector } from "react-redux";
import { type LayoutRootState, type LayoutState, selectLayout } from "../store/layout.slice";

/** Whether the viewport is narrow (a phone) and whether the drawer is open. */
export function useLayoutRepository(): LayoutState {
	return useSelector((state: LayoutRootState) => selectLayout(state));
}
