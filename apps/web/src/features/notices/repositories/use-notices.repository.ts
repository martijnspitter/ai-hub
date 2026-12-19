import { useSelector } from "react-redux";
import { type Notice, selectNotices } from "@/core/store/notices.slice";

export type { Notice };

export function useNoticesRepository(): readonly Notice[] {
	return useSelector(selectNotices);
}
