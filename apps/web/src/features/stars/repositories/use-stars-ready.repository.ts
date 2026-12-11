import { useSelector } from "react-redux";
import { type StarsRootState, selectStarsReady } from "../store/stars.slice";

/** Whether the stars of channels and direct conversations are all known (the conversations' list has answered). */
export function useStarsReadyRepository(): boolean {
	return useSelector((state: StarsRootState) => selectStarsReady(state));
}
