import { useSelector } from "react-redux";
import { selectLoadedServerInfo, selectServerInfo } from "../store/server-info.slice";
import type { ServerInfo } from "../types/server-info.types";

export function useServerInfoRepository(): ServerInfo | null {
	return useSelector(selectServerInfo);
}

/** What the hub said when this page loaded: the build the page runs. */
export function useLoadedServerInfoRepository(): ServerInfo | null {
	return useSelector(selectLoadedServerInfo);
}
