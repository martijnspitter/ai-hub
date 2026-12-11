import { useSelector } from "react-redux";
import {
	type ConnectionsRootState,
	selectConnectionDraft,
	selectConnectionRevocation,
	selectConnections,
	selectMasterKeyMissing,
} from "../store/connections.slice";

/** The org's connections, newest first; null until read. */
export function useConnectionsRepository() {
	return useSelector(selectConnections);
}

/** The hub's `master_key_missing` answer, or null. */
export function useMasterKeyMissingRepository() {
	return useSelector(selectMasterKeyMissing);
}

/** The Connect dialog this view has open (what was typed, secrets included), or null. */
export function useConnectionDraftRepository(scope: string) {
	return useSelector((state: ConnectionsRootState) => selectConnectionDraft(state, scope));
}

/** The revocation this view asks to confirm, or null. */
export function useConnectionRevocationRepository(scope: string) {
	return useSelector((state: ConnectionsRootState) => selectConnectionRevocation(state, scope));
}
