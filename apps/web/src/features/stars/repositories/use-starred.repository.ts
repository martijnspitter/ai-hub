import { useSelector } from "react-redux";
import { type StarsRootState, selectStarred } from "../store/stars.slice";

/** The ids of the channels and direct conversations you starred, on the hub (the same in every browser). */
export function useStarredRepository(): readonly string[] {
	return useSelector((state: StarsRootState) => selectStarred(state));
}
