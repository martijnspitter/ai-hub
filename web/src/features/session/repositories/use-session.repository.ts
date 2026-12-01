import { useSelector } from "react-redux";
import { type SessionState, selectSession } from "../store/session.slice";

export function useSessionRepository(): SessionState {
	return useSelector(selectSession);
}
