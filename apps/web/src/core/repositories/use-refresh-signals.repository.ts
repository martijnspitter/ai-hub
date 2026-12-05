import { useSelector } from "react-redux";
import { selectLongAbsences } from "../store/app-view.slice";
import { selectReconnects } from "../store/sync.slice";

/** How many times the event stream came back after a drop. A count that changes means "read again". */
export function useReconnectsRepository(): number {
	return useSelector(selectReconnects);
}

/** How many times the person came back after a long absence. A count that changes means "read again". */
export function useLongAbsencesRepository(): number {
	return useSelector(selectLongAbsences);
}
