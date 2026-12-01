import { useSelector } from "react-redux";
import { selectServerInfo } from "../store/server-info.slice";
import type { ServerInfo } from "../types/server-info.types";

export function useServerInfoRepository(): ServerInfo | null {
	return useSelector(selectServerInfo);
}
