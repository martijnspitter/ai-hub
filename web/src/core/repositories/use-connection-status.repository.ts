import { useSelector } from "react-redux";
import { type ConnectionStatus, selectConnection } from "../store/sync.slice";

export type { ConnectionStatus };

export function useConnectionStatusRepository(): ConnectionStatus {
	return useSelector(selectConnection);
}
