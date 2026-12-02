import { useSelector } from "react-redux";
import { type DevLoginRootState, selectDevLogin } from "../store/dev-login.slice";
import type { DevLoginInput } from "../types/session.types";

/** What is typed into the dev login form of this view scope. */
export function useDevLoginRepository(scope: string): DevLoginInput {
	return useSelector((state: DevLoginRootState) => selectDevLogin(state, scope));
}
