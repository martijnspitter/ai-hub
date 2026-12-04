import { useSelector } from "react-redux";
import { selectCursor } from "../store/sync.slice";

/** The highest event seq the app has applied: everything up to it has been shown. Null before bootstrap. */
export function useSyncCursorRepository(): number | null {
	return useSelector(selectCursor);
}
