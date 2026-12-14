import { useSelector } from "react-redux";
import {
	type HubCommandsRootState,
	selectHubCommandPeople,
	selectHubExtensions,
	selectHubExtensionsStale,
	selectWithdrawal,
} from "../store/hub-commands.slice";

/** The hub's extensions with their switches; null until read. */
export function useHubExtensionsRepository() {
	return useSelector(selectHubExtensions);
}

/** An extension was offered since the read: read again. */
export function useHubExtensionsStaleRepository() {
	return useSelector(selectHubExtensionsStale);
}

/** Names of the admins who offered extensions, by user id. */
export function useHubCommandPeopleRepository() {
	return useSelector(selectHubCommandPeople);
}

/** The withdrawal this view asks to confirm, or null. */
export function useWithdrawalRepository(scope: string) {
	return useSelector((state: HubCommandsRootState) => selectWithdrawal(state, scope));
}
