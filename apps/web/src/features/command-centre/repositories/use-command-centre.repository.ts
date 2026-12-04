import { useSelector } from "react-redux";
import { selectCommandCentre } from "../store/command-centre.slice";

/** Which overlay is open, what is searched for, and what the person ran lately. */
export function useCommandCentreRepository() {
	return useSelector(selectCommandCentre);
}
