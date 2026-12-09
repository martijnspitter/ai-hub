import { useSelector } from "react-redux";
import { selectServiceConnected } from "../store/services.slice";

/** Whether the org has connected a service (`"github"`, `"linear"`): what the hub said at start and the events since. */
export function useServiceConnectedRepository(kind: string): boolean {
	return useSelector(selectServiceConnected(kind));
}
