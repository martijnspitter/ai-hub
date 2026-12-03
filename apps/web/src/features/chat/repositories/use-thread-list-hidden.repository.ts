import { useSelector } from "react-redux";
import {
	type HiddenThreadListsRootState,
	selectThreadListHidden,
} from "../store/hidden-thread-lists.slice";

/** Whether the person hid the thread list of this chat view (`[`). */
export function useThreadListHiddenRepository(scope: string): boolean {
	return useSelector((state: HiddenThreadListsRootState) => selectThreadListHidden(state, scope));
}
