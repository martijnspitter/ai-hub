import { useSelector } from "react-redux";
import { type PickerRootState, selectOpenPicker } from "../store/picker.slice";
import type { PickerId } from "../types/sidebar.types";

/** Which of the sidebar's pickers is open, if any. */
export function usePickerRepository(): PickerId | null {
	return useSelector((state: PickerRootState) => selectOpenPicker(state));
}
