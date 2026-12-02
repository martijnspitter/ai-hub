import { useSelector } from "react-redux";
import {
	type RequestStatus,
	type RequestsRootState,
	selectRequestStatus,
} from "../store/requests.slice";

export type { RequestStatus };

/** How a read shows: loading until it answered (also before it started), then ready or failed. */
export type LoadStatus = "loading" | "ready" | "failed";

/** Where a request a view started with `IViewScopeService.track` stands; null before it started. */
export function useRequestStatusRepository(scope: string, name: string): RequestStatus | null {
	return useSelector((state: RequestsRootState) => selectRequestStatus(state, scope, name));
}

/** A read a view started with `IViewScopeService.track`, as it shows. */
export function useLoadStatusRepository(scope: string, name: string): LoadStatus {
	const status = useRequestStatusRepository(scope, name);
	return status === "done" ? "ready" : status === "failed" ? "failed" : "loading";
}
