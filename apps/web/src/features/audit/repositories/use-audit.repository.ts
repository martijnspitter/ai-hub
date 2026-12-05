import { useSelector } from "react-redux";
import { type AuditRootState, type AuditState, selectAudit } from "../store/audit.slice";

/** The audit log as last read: the filter, the entries so far and where the next page starts. */
export function useAuditRepository(): AuditState {
	return useSelector((state: AuditRootState) => selectAudit(state));
}
