import { useSelector } from "react-redux";
import { selectSpacesNeedingYou } from "../store/inbox.slice";

/** The spaces (channels, direct conversations) with an open mention or ask for you: a muted channel's dot. */
export function useSpacesNeedingYouRepository(): Readonly<Record<string, true>> {
	return useSelector(selectSpacesNeedingYou);
}
